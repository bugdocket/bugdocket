package httpapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"bugdocket/internal/store"

	"github.com/jackc/pgx/v5"
)

func TestIngestListenersEnforceReach(t *testing.T) {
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
		t.Fatalf("admin: created=%v err=%v", created, err)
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
	keys, err := st.ListIngestKeys(ctx, user.OrganisationID, "https://bugs.example.com", "https://ingest.internal:8081")
	if err != nil || len(keys) != 1 || keys[0].Reach != store.ReachExternal || keys[0].InternalDSN != "" {
		t.Fatalf("setup key: %+v %v", keys, err)
	}
	pub, sec, dsnID := dsnParts(t, keys[0].DSN)

	srv := &Server{
		Store:     st,
		PublicURL: "https://bugs.example.com",
		IngestURL: "https://ingest.internal:8081",
		Frontend:  "https://bugs.example.com",
	}
	public := srv.Handler()
	private := srv.IngestHandler()

	if code := postLogin(public); code == http.StatusNotFound {
		t.Fatal("public listener lost the login route")
	}
	if code := postLogin(private); code != http.StatusNotFound {
		t.Fatalf("private listener served login: %d", code)
	}

	if code, body := postStore(public, dsnID, pub, "wrong"); code != http.StatusUnauthorized {
		t.Fatalf("bad secret on public: %d %s", code, body)
	}
	if code, body := postStore(private, dsnID, pub, sec); code != http.StatusForbidden || !strings.Contains(body, store.ErrIngestReach.Error()) {
		t.Fatalf("external key on private listener: %d %s", code, body)
	}
	if code, body := postStore(public, dsnID, pub, sec); code != http.StatusOK {
		t.Fatalf("external key on public listener: %d %s", code, body)
	}

	if _, err := st.UpdateIngestKeyReach(ctx, user.OrganisationID, keys[0].ID, store.ReachInternal, srv.PublicURL, srv.IngestURL); err != nil {
		t.Fatal(err)
	}
	if code, body := postStore(public, dsnID, pub, sec); code != http.StatusForbidden {
		t.Fatalf("internal key on public listener: %d %s", code, body)
	}
	if code, body := postStore(private, dsnID, pub, sec); code != http.StatusOK {
		t.Fatalf("internal key on private listener: %d %s", code, body)
	}

	if _, err := st.UpdateIngestKeyReach(ctx, user.OrganisationID, keys[0].ID, store.ReachBoth, srv.PublicURL, srv.IngestURL); err != nil {
		t.Fatal(err)
	}
	if code, body := postStore(public, dsnID, pub, sec); code != http.StatusOK {
		t.Fatalf("both on public: %d %s", code, body)
	}
	if code, body := postStore(private, dsnID, pub, sec); code != http.StatusOK {
		t.Fatalf("both on private: %d %s", code, body)
	}

	code, resp := patchIngestKey(public, keys[0].ID, `{"archived":true,"reach":"external"}`)
	if code != http.StatusBadRequest || !strings.Contains(resp, "not both") {
		t.Fatalf("archive and reach together: %d %s", code, resp)
	}
	after, err := st.ListIngestKeys(ctx, user.OrganisationID, srv.PublicURL, srv.IngestURL)
	if err != nil || len(after) != 1 || after[0].Reach != store.ReachBoth {
		t.Fatalf("key after rejected patch: %+v %v", after, err)
	}
}

func patchIngestKey(h http.Handler, id, body string) (int, string) {
	login := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"email":"`+store.AdminEmail+`","password":"password12"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://bugs.example.com")
	h.ServeHTTP(login, req)
	if login.Code != http.StatusOK {
		return login.Code, login.Body.String()
	}
	w := httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/api/ingest-keys/"+id, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://bugs.example.com")
	for _, c := range login.Result().Cookies() {
		req.AddCookie(c)
	}
	h.ServeHTTP(w, req)
	return w.Code, w.Body.String()
}

func postLogin(h http.Handler) int {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"email":"nobody@example.com","password":"password12"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://bugs.example.com")
	h.ServeHTTP(w, req)
	return w.Code
}

func postStore(h http.Handler, dsnID int, pub, sec string) (int, string) {
	body := map[string]any{
		"event_id":    randomID(),
		"platform":    "python",
		"environment": "production",
		"level":       "error",
		"exception": map[string]any{
			"values": []any{map[string]any{
				"type": "ValueError", "value": "boom",
				"stacktrace": map[string]any{"frames": []any{map[string]any{"filename": "a.py", "function": "f", "in_app": true}}},
			}},
		},
	}
	raw, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/%d/store/", dsnID), bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Sentry-Auth", fmt.Sprintf("Sentry sentry_key=%s, sentry_secret=%s", pub, sec))
	h.ServeHTTP(w, req)
	return w.Code, w.Body.String()
}

func dsnParts(t *testing.T, dsn string) (pub, sec string, id int) {
	t.Helper()
	rest := strings.TrimPrefix(dsn, "https://")
	user, host, ok := strings.Cut(rest, "@")
	if !ok {
		t.Fatalf("dsn %q", dsn)
	}
	pub, sec, ok = strings.Cut(user, ":")
	if !ok {
		t.Fatalf("dsn user %q", user)
	}
	_, path, ok := strings.Cut(host, "/")
	if !ok {
		t.Fatalf("dsn host %q", host)
	}
	if _, err := fmt.Sscanf(path, "%d", &id); err != nil {
		t.Fatal(err)
	}
	return pub, sec, id
}

func randomID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

var pghttpSeq atomic.Uint64

func migrateTestDatabase(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("requires docker")
	}
	name := fmt.Sprintf("bugdocket-pghttp-%d-%d", os.Getpid(), pghttpSeq.Add(1))
	cmd := exec.Command("docker", "run", "-d", "--rm",
		"--name", name,
		"-e", "POSTGRES_USER=bugdocket",
		"-e", "POSTGRES_PASSWORD=bugdocket",
		"-e", "POSTGRES_DB=bugdocket",
		"-p", "127.0.0.1::5432",
		"--tmpfs", "/var/lib/postgresql/data",
		"postgres:17",
	)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("docker run: %v\n%s%s", err, stdout.Bytes(), stderr.Bytes())
	}
	id := strings.TrimSpace(stdout.String())
	if i := strings.LastIndex(id, "\n"); i >= 0 {
		id = strings.TrimSpace(id[i+1:])
	}
	t.Cleanup(func() {
		_ = exec.Command("docker", "rm", "-fv", id).Run()
	})
	var port string
	deadline := time.Now().Add(20 * time.Second)
	for {
		inspect, inspectErr := exec.Command("docker", "inspect", "-f",
			`{{(index (index .NetworkSettings.Ports "5432/tcp") 0).HostPort}}`, id).CombinedOutput()
		port = strings.TrimSpace(string(inspect))
		if inspectErr == nil && port != "" && !strings.Contains(port, "no value") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("postgres port: %v %s", inspectErr, inspect)
		}
		time.Sleep(100 * time.Millisecond)
	}
	base := fmt.Sprintf("postgres://bugdocket:bugdocket@127.0.0.1:%s/bugdocket?sslmode=disable", port)
	deadline = time.Now().Add(30 * time.Second)
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		conn, connErr := pgx.Connect(ctx, base)
		cancel()
		if connErr == nil {
			conn.Close(context.Background())
			break
		}
		if time.Now().After(deadline) {
			t.Fatal(connErr)
		}
		time.Sleep(200 * time.Millisecond)
	}
	dbName := fmt.Sprintf("t%d", time.Now().UnixNano())
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, "CREATE DATABASE "+dbName); err != nil {
		t.Fatal(err)
	}
	dbURL := fmt.Sprintf("postgres://bugdocket:bugdocket@127.0.0.1:%s/%s?sslmode=disable", port, dbName)
	if err := store.Migrate(ctx, dbURL); err != nil {
		t.Fatal(err)
	}
	return dbURL
}
