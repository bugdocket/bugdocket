package httpapi

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bugdocket/internal/store"

	"github.com/andybalholm/brotli"
	"github.com/klauspost/compress/zstd"
)

type ingestFixture struct {
	h     http.Handler
	st    *store.Store
	user  store.User
	dsnID int
	pub   string
	sec   string
	dsn   string
}

func ingestHTTPServer(t *testing.T) ingestFixture {
	t.Helper()
	h, st, user := groupingAPIServer(t)
	keys, err := st.ListIngestKeys(context.Background(), user.OrganisationID, "https://bugs.example.com", "")
	if err != nil || len(keys) != 1 {
		t.Fatalf("keys: %+v %v", keys, err)
	}
	pub, sec, id := dsnParts(t, keys[0].DSN)
	return ingestFixture{h: h, st: st, user: user, dsnID: id, pub: pub, sec: sec, dsn: keys[0].DSN}
}

func TestCompressedAndEnvelopeIngest(t *testing.T) {
	fx := ingestHTTPServer(t)
	event := fmt.Sprintf(`{"event_id":"%s","platform":"python","level":"error","exception":{"values":[{"type":"ValueError","value":"gzip boom"}]}}`, strings.ReplaceAll(randomID(), "-", ""))
	envelope := sentryEnvelope(fx.dsn, event)

	if code, body := postEnvelope(fx, envelope, "", true); code != http.StatusOK {
		t.Fatalf("plain envelope: %d %s", code, body)
	}
	assertIssue(t, fx, "gzip boom")

	event = fmt.Sprintf(`{"event_id":"%s","platform":"go","level":"error","exception":{"values":[{"type":"Error","value":"gzip store"}]}}`, strings.ReplaceAll(randomID(), "-", ""))
	if code, body := postStoreBody(fx, gzipBytes(t, []byte(event)), "gzip", true); code != http.StatusOK {
		t.Fatalf("gzip store: %d %s", code, body)
	}

	for _, enc := range []string{"gzip", "x-gzip", "deflate", "br", "zstd"} {
		msg := enc + " envelope"
		event = fmt.Sprintf(`{"event_id":"%s","platform":"python","level":"error","exception":{"values":[{"type":"ValueError","value":"%s"}]}}`, strings.ReplaceAll(randomID(), "-", ""), msg)
		body := compressBody(t, enc, []byte(sentryEnvelope(fx.dsn, event)))
		if code, resp := postEnvelope(fx, string(body), enc, true); code != http.StatusOK {
			t.Fatalf("%s: %d %s", enc, code, resp)
		}
		assertIssue(t, fx, msg)
	}

	if code, body := postEnvelope(fx, "not-gzip-payload", "gzip", true); code != http.StatusBadRequest || !strings.Contains(body, "The event payload could not be decompressed.") {
		t.Fatalf("corrupt gzip: %d %s", code, body)
	}
	if code, body := postEnvelope(fx, envelope, "lz4", true); code != http.StatusUnsupportedMediaType || !strings.Contains(body, "This server accepts gzip, deflate, br, or zstd.") {
		t.Fatalf("unknown encoding: %d %s", code, body)
	}
}

func TestIngestAuthSizeAndParse(t *testing.T) {
	fx := ingestHTTPServer(t)
	empty := `{"event_id":"fc6d8c0c43fc4630ad850ee518f1b9d0"}` + "\n"
	if code, _ := postEnvelope(fx, empty, "", false); code != http.StatusUnauthorized {
		t.Fatalf("unauth empty: %d", code)
	}
	if code, _ := postEnvelope(fx, string(gzipBytes(t, []byte(empty))), "gzip", false); code != http.StatusUnauthorized {
		t.Fatalf("unauth gzip: %d", code)
	}
	if code, _ := postEnvelope(fx, "not-an-envelope", "", false); code != http.StatusUnauthorized {
		t.Fatalf("unauth garbage: %d", code)
	}
	if code, _ := postStoreBody(fx, []byte(`{"message":""}`), "", false); code != http.StatusUnauthorized {
		t.Fatalf("unauth non-error: %d", code)
	}
	if code, _ := postStoreBody(fx, []byte(`{`), "", false); code != http.StatusUnauthorized {
		t.Fatalf("unauth malformed: %d", code)
	}

	session := "{}\n{\"type\":\"session\",\"length\":16}\n{\"sid\":\"abc123\"}\n"
	if code, body := postEnvelope(fx, session, "", true); code != http.StatusOK {
		t.Fatalf("session: %d %s", code, body)
	}
	if n := issueCount(t, fx); n != 0 {
		t.Fatalf("session created %d issues", n)
	}

	if code, body := postStoreBody(fx, []byte(`{"message":""}`), "", true); code != http.StatusOK {
		t.Fatalf("auth non-error: %d %s", code, body)
	}
	if n := issueCount(t, fx); n != 0 {
		t.Fatalf("non-error created %d issues", n)
	}

	if code, body := postStoreBody(fx, []byte(`{`), "", true); code != http.StatusBadRequest || !strings.Contains(body, "The event payload is not valid JSON.") {
		t.Fatalf("malformed store: %d %s", code, body)
	}

	event := fmt.Sprintf(`{"event_id":"%s","message":"trunc"}`, strings.ReplaceAll(randomID(), "-", ""))
	short := "{}\n" + fmt.Sprintf(`{"type":"event","length":%d}`, len(event)+8) + "\n" + event
	if code, body := postEnvelope(fx, short, "", true); code != http.StatusBadRequest || !strings.Contains(body, "The envelope is incomplete. Send the full payload.") {
		t.Fatalf("truncated: %d %s", code, body)
	}

	okEvent := padEvent(t, maxIngestBytes)
	if code, body := postStoreBody(fx, okEvent, "", true); code != http.StatusOK {
		t.Fatalf("exact 2MiB: %d %s", code, body)
	}
	tooBig := append(okEvent, ' ')
	if code, body := postStoreBody(fx, tooBig, "", true); code != http.StatusRequestEntityTooLarge || !strings.Contains(body, "Event is too large (2 MB max).") {
		t.Fatalf("oversize store: %d %s", code, body)
	}
	if code, body := postEnvelope(fx, string(tooBig), "", true); code != http.StatusRequestEntityTooLarge || !strings.Contains(body, "Event is too large (2 MB max).") {
		t.Fatalf("oversize envelope: %d %s", code, body)
	}
	expanded := gzipBytes(t, bytes.Repeat([]byte("a"), maxIngestBytes+50))
	if code, body := postStoreBody(fx, expanded, "gzip", true); code != http.StatusRequestEntityTooLarge || !strings.Contains(body, "Event is too large (2 MB max).") {
		t.Fatalf("gzip bomb: %d %s", code, body)
	}

	if _, err := fx.st.CreateIngestKey(context.Background(), fx.user.OrganisationID, "Spare", store.ReachExternal, "https://bugs.example.com", ""); err != nil {
		t.Fatal(err)
	}
	keys, err := fx.st.ListIngestKeys(context.Background(), fx.user.OrganisationID, "https://bugs.example.com", "")
	if err != nil {
		t.Fatal(err)
	}
	var archiveID string
	for _, k := range keys {
		if k.DSNID == fx.dsnID {
			archiveID = k.ID
		}
	}
	if err := fx.st.ArchiveIngestKey(context.Background(), fx.user.OrganisationID, archiveID); err != nil {
		t.Fatal(err)
	}
	event = fmt.Sprintf(`{"event_id":"%s","message":"after archive"}`, strings.ReplaceAll(randomID(), "-", ""))
	if code, _ := postStoreBody(fx, []byte(event), "", true); code != http.StatusUnauthorized {
		t.Fatalf("archived http: %d", code)
	}
}

func TestIngestRateLimit(t *testing.T) {
	t.Setenv("SECRET_KEY", "test-secret-key-not-for-production-use")
	dbURL := migrateTestDatabase(t)
	ctx := context.Background()
	st, err := store.Connect(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	created, password, err := st.EnsureAdmin(ctx)
	if err != nil || !created {
		t.Fatalf("admin: %v %v", created, err)
	}
	user, _, err := st.Login(ctx, store.AdminEmail, password)
	if err != nil {
		t.Fatal(err)
	}
	_, user, err = st.CompleteSetup(ctx, user, store.SetupInput{
		Name: "Owner", Password: "password12", OrgName: t.Name(),
		TeamName: "Engineering", ProjectName: "App", ProjectKey: "APP",
	}, "https://bugs.example.com")
	if err != nil {
		t.Fatal(err)
	}
	keys, err := st.ListIngestKeys(ctx, user.OrganisationID, "https://bugs.example.com", "")
	if err != nil {
		t.Fatal(err)
	}
	pub, sec, id := dsnParts(t, keys[0].DSN)
	fx := ingestFixture{
		h:     (&Server{Store: st, PublicURL: "https://bugs.example.com", Frontend: "https://bugs.example.com", IngestRateLimit: 2}).Handler(),
		st:    st,
		user:  user,
		dsnID: id, pub: pub, sec: sec, dsn: keys[0].DSN,
	}
	for i := 0; i < 2; i++ {
		event := fmt.Sprintf(`{"event_id":"%s","message":"rate %d"}`, strings.ReplaceAll(randomID(), "-", ""), i)
		if code, body := postStoreBody(fx, []byte(event), "", true); code != http.StatusOK {
			t.Fatalf("under limit %d: %d %s", i, code, body)
		}
	}
	event := fmt.Sprintf(`{"event_id":"%s","message":"rate overflow"}`, strings.ReplaceAll(randomID(), "-", ""))
	w := httptest.NewRecorder()
	req := storeRequest(fx, []byte(event), "", true)
	fx.h.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests || !strings.Contains(w.Body.String(), "Too many events. Try again shortly.") || w.Header().Get("Retry-After") == "" {
		t.Fatalf("rate: %d %s retry=%s", w.Code, w.Body.String(), w.Header().Get("Retry-After"))
	}
}

func sentryEnvelope(dsn, event string) string {
	return fmt.Sprintf("{\"event_id\":\"%s\",\"dsn\":%q}\n{\"type\":\"event\",\"length\":%d}\n%s\n",
		strings.ReplaceAll(randomID(), "-", ""), dsn, len(event), event)
}

func postEnvelope(fx ingestFixture, body, encoding string, auth bool) (int, string) {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/%d/envelope/", fx.dsnID), strings.NewReader(body))
	if encoding != "" {
		req.Header.Set("Content-Encoding", encoding)
	}
	if auth {
		req.Header.Set("X-Sentry-Auth", fmt.Sprintf("Sentry sentry_key=%s, sentry_secret=%s", fx.pub, fx.sec))
	}
	fx.h.ServeHTTP(w, req)
	return w.Code, w.Body.String()
}

func postStoreBody(fx ingestFixture, body []byte, encoding string, auth bool) (int, string) {
	w := httptest.NewRecorder()
	req := storeRequest(fx, body, encoding, auth)
	fx.h.ServeHTTP(w, req)
	return w.Code, w.Body.String()
}

func storeRequest(fx ingestFixture, body []byte, encoding string, auth bool) *http.Request {
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/%d/store/", fx.dsnID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if encoding != "" {
		req.Header.Set("Content-Encoding", encoding)
	}
	if auth {
		req.Header.Set("X-Sentry-Auth", fmt.Sprintf("Sentry sentry_key=%s, sentry_secret=%s", fx.pub, fx.sec))
	}
	return req
}

func gzipBytes(t *testing.T, raw []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func compressBody(t *testing.T, enc string, raw []byte) []byte {
	t.Helper()
	switch enc {
	case "gzip", "x-gzip":
		return gzipBytes(t, raw)
	case "deflate":
		var buf bytes.Buffer
		zw := zlib.NewWriter(&buf)
		if _, err := zw.Write(raw); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	case "br":
		var buf bytes.Buffer
		zw := brotli.NewWriter(&buf)
		if _, err := zw.Write(raw); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	case "zstd":
		encd, err := zstd.NewWriter(nil)
		if err != nil {
			t.Fatal(err)
		}
		defer encd.Close()
		return encd.EncodeAll(raw, nil)
	default:
		t.Fatalf("enc %s", enc)
		return nil
	}
}

func padEvent(t *testing.T, size int) []byte {
	t.Helper()
	base := map[string]any{
		"event_id": strings.ReplaceAll(randomID(), "-", ""),
		"message":  "padded",
		"pad":      "",
	}
	raw, err := json.Marshal(base)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) > size {
		t.Fatal("base too big")
	}
	base["pad"] = strings.Repeat("a", size-len(raw))
	raw, err = json.Marshal(base)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) != size {
		// JSON quoting keeps pad ASCII 1:1, but marshal may differ by a few bytes if keys reorder.
		delta := size - len(raw)
		base["pad"] = strings.Repeat("a", size-len(raw)+delta)
		raw, err = json.Marshal(base)
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(raw) > size {
		t.Fatalf("padded %d > %d", len(raw), size)
	}
	if len(raw) < size {
		// trailing spaces keep JSON valid
		raw = append(raw, bytes.Repeat([]byte(" "), size-len(raw))...)
	}
	return raw
}

func assertIssue(t *testing.T, fx ingestFixture, titlePart string) {
	t.Helper()
	list, err := fx.st.ListIssues(context.Background(), fx.user, store.IssueListQuery{
		Statuses: []string{"open"}, Envs: []string{"all"}, Page: 1, PageSize: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, iss := range list.Items {
		if strings.Contains(iss.Title, titlePart) {
			return
		}
	}
	t.Fatalf("missing issue %q in %+v", titlePart, list.Items)
}

func issueCount(t *testing.T, fx ingestFixture) int {
	t.Helper()
	list, err := fx.st.ListIssues(context.Background(), fx.user, store.IssueListQuery{
		Statuses: []string{"all"}, Envs: []string{"all"}, Page: 1, PageSize: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	return list.Total
}

func TestDeflateRawAccepted(t *testing.T) {
	fx := ingestHTTPServer(t)
	event := fmt.Sprintf(`{"event_id":"%s","message":"raw deflate"}`, strings.ReplaceAll(randomID(), "-", ""))
	var buf bytes.Buffer
	fw, err := flate.NewWriter(&buf, flate.DefaultCompression)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write([]byte(event)); err != nil {
		t.Fatal(err)
	}
	if err := fw.Close(); err != nil {
		t.Fatal(err)
	}
	if code, body := postStoreBody(fx, buf.Bytes(), "deflate", true); code != http.StatusOK {
		t.Fatalf("raw deflate: %d %s", code, body)
	}
}
