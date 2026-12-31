package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"bugdocket/internal/linear"
	"bugdocket/internal/slack"
	"bugdocket/internal/store"
)

func TestIssueCommentAPI(t *testing.T) {
	t.Setenv("SECRET_KEY", "test-secret-key-not-for-production-use")
	dbURL := migrateTestDatabase(t)
	ctx := context.Background()
	st, err := store.Connect(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)

	createdAdmin, password, err := st.EnsureAdmin(ctx)
	if err != nil || !createdAdmin {
		t.Fatalf("admin: created=%v err=%v", createdAdmin, err)
	}
	owner, _, err := st.Login(ctx, store.AdminEmail, password)
	if err != nil {
		t.Fatal(err)
	}
	_, owner, err = st.CompleteSetup(ctx, owner, store.SetupInput{
		Name: "Owner", Password: "password12", OrgName: t.Name(),
		TeamName: "Engineering", ProjectName: "App", ProjectKey: "APP",
	}, "https://bugs.example.com")
	if err != nil {
		t.Fatal(err)
	}
	keys, err := st.ListIngestKeys(ctx, owner.OrganisationID, "https://bugs.example.com", "")
	if err != nil || len(keys) != 1 {
		t.Fatalf("setup key: %+v %v", keys, err)
	}
	pub, sec, dsnID := dsnParts(t, keys[0].DSN)

	teams, err := st.ListTeams(ctx, owner.OrganisationID, false)
	if err != nil || len(teams) != 1 {
		t.Fatalf("teams: %+v %v", teams, err)
	}
	memberInv, err := st.CreateInvite(ctx, owner.OrganisationID, owner.ID, "member@example.com", "member", []string{teams[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.AcceptInvite(ctx, memberInv.Token, "member-pass-1"); err != nil {
		t.Fatal(err)
	}
	support, err := st.CreateTeam(ctx, owner.OrganisationID, owner.ID, "Support")
	if err != nil {
		t.Fatal(err)
	}
	outInv, err := st.CreateInvite(ctx, owner.OrganisationID, owner.ID, "out@example.com", "member", []string{support.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.AcceptInvite(ctx, outInv.Token, "out-pass-12"); err != nil {
		t.Fatal(err)
	}

	h := (&Server{Store: st, PublicURL: "https://bugs.example.com", Frontend: "https://bugs.example.com"}).Handler()
	if code, body := postStore(h, dsnID, pub, sec); code != http.StatusOK {
		t.Fatalf("ingest: %d %s", code, body)
	}

	if code, _ := commentJSON(h, nil, http.MethodPost, "/api/issues/APP-1/comments", `{"body":"hi"}`); code != http.StatusUnauthorized {
		t.Fatalf("anon create: %d", code)
	}

	ownerCookies := loginCookies(t, h, store.AdminEmail, "password12")
	memberCookies := loginCookies(t, h, "member@example.com", "member-pass-1")
	outCookies := loginCookies(t, h, "out@example.com", "out-pass-12")

	if code, body := commentJSON(h, ownerCookies, http.MethodPost, "/api/issues/APP-1/comments", `{"body":"   "}`); code != http.StatusBadRequest || !strings.Contains(body, "comment required") {
		t.Fatalf("empty: %d %s", code, body)
	}

	code, body := commentJSON(h, memberCookies, http.MethodPost, "/api/issues/APP-1/comments", `{"body":"  **retry** the worker  "}`)
	if code != http.StatusCreated {
		t.Fatalf("member create: %d %s", code, body)
	}
	var created store.HistoryEntry
	if err := json.Unmarshal([]byte(body), &created); err != nil {
		t.Fatal(err)
	}
	if created.Kind != "commented" || created.Body == nil || *created.Body != "**retry** the worker" || !created.CanEdit {
		t.Fatalf("created %+v", created)
	}

	code, body = commentJSON(h, ownerCookies, http.MethodGet, "/api/issues/APP-1/history", "")
	if code != http.StatusOK || !strings.Contains(body, `"kind":"commented"`) || !strings.Contains(body, "**retry** the worker") {
		t.Fatalf("history: %d %s", code, body)
	}

	if code, body := commentJSON(h, outCookies, http.MethodGet, "/api/issues/APP-1/history", ""); code != http.StatusNotFound {
		t.Fatalf("outsider history: %d %s", code, body)
	}
	if code, body := commentJSON(h, outCookies, http.MethodPost, "/api/issues/APP-1/comments", `{"body":"nope"}`); code != http.StatusNotFound {
		t.Fatalf("outsider create: %d %s", code, body)
	}

	path := "/api/issues/APP-1/comments/" + created.ID
	if code, body := commentJSON(h, ownerCookies, http.MethodPost, "/api/issues/APP-1/comments", `{"body":"owner note"}`); code != http.StatusCreated {
		t.Fatalf("owner create: %d %s", code, body)
	}
	var ownerComment store.HistoryEntry
	code, body = commentJSON(h, ownerCookies, http.MethodGet, "/api/issues/APP-1/history", "")
	if code != http.StatusOK {
		t.Fatalf("history after owner: %d %s", code, body)
	}
	var history []store.HistoryEntry
	if err := json.Unmarshal([]byte(body), &history); err != nil {
		t.Fatal(err)
	}
	for _, entry := range history {
		if entry.Kind == "commented" && entry.Body != nil && *entry.Body == "owner note" {
			ownerComment = entry
		}
	}
	if ownerComment.ID == "" {
		t.Fatal("owner comment missing from history")
	}

	if code, body := commentJSON(h, memberCookies, http.MethodPatch, "/api/issues/APP-1/comments/"+ownerComment.ID, `{"body":"nope"}`); code != http.StatusForbidden || !strings.Contains(body, "only the author or an owner") {
		t.Fatalf("member edit owner: %d %s", code, body)
	}
	if code, body := commentJSON(h, memberCookies, http.MethodDelete, "/api/issues/APP-1/comments/"+ownerComment.ID, ""); code != http.StatusForbidden || !strings.Contains(body, "only the author or an owner") {
		t.Fatalf("member delete owner: %d %s", code, body)
	}

	code, body = commentJSON(h, memberCookies, http.MethodPatch, path, `{"body":"fixed in 1.4"}`)
	if code != http.StatusOK {
		t.Fatalf("author edit: %d %s", code, body)
	}
	var edited store.HistoryEntry
	if err := json.Unmarshal([]byte(body), &edited); err != nil {
		t.Fatal(err)
	}
	if edited.Body == nil || *edited.Body != "fixed in 1.4" {
		t.Fatalf("edited %+v", edited)
	}

	code, body = commentJSON(h, ownerCookies, http.MethodPatch, path, `{"body":"owner rewrite"}`)
	if code != http.StatusOK || !strings.Contains(body, "owner rewrite") {
		t.Fatalf("owner edit: %d %s", code, body)
	}

	if code, body := commentJSON(h, memberCookies, http.MethodDelete, path, ""); code != http.StatusNoContent {
		t.Fatalf("author delete: %d %s", code, body)
	}
	if code, body := commentJSON(h, ownerCookies, http.MethodDelete, "/api/issues/APP-1/comments/"+ownerComment.ID, ""); code != http.StatusNoContent {
		t.Fatalf("owner delete: %d %s", code, body)
	}
	code, body = commentJSON(h, ownerCookies, http.MethodGet, "/api/issues/APP-1/history", "")
	if code != http.StatusOK || strings.Contains(body, `"kind":"commented"`) {
		t.Fatalf("history after delete: %d %s", code, body)
	}
}

func TestIssueCommentSyncAPI(t *testing.T) {
	t.Setenv("SECRET_KEY", "test-secret-key-not-for-production-use")
	dbURL := migrateTestDatabase(t)
	ctx := context.Background()
	st, err := store.Connect(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)

	createdAdmin, password, err := st.EnsureAdmin(ctx)
	if err != nil || !createdAdmin {
		t.Fatalf("admin: created=%v err=%v", createdAdmin, err)
	}
	owner, _, err := st.Login(ctx, store.AdminEmail, password)
	if err != nil {
		t.Fatal(err)
	}
	_, owner, err = st.CompleteSetup(ctx, owner, store.SetupInput{
		Name: "Owner", Password: "password12", OrgName: t.Name(),
		TeamName: "Engineering", ProjectName: "App", ProjectKey: "APP",
	}, "https://bugs.example.com")
	if err != nil {
		t.Fatal(err)
	}
	keys, err := st.ListIngestKeys(ctx, owner.OrganisationID, "https://bugs.example.com", "")
	if err != nil || len(keys) != 1 {
		t.Fatalf("setup key: %+v %v", keys, err)
	}
	pub, sec, dsnID := dsnParts(t, keys[0].DSN)

	var slackMu sync.Mutex
	var slackPosts []map[string]any
	slackSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		slackMu.Lock()
		slackPosts = append(slackPosts, body)
		slackMu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"channel":"C123","ts":"9.9"}`))
	}))
	t.Cleanup(slackSrv.Close)

	var linearMu sync.Mutex
	var linearComments []map[string]any
	linearSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		query, _ := body["query"].(string)
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(query, "commentCreate") {
			linearMu.Lock()
			linearComments = append(linearComments, body)
			linearMu.Unlock()
			_, _ = w.Write([]byte(`{"data":{"commentCreate":{"success":true,"comment":{"id":"cmt_1"}}}}`))
			return
		}
		if strings.Contains(query, "commentUpdate") {
			linearMu.Lock()
			linearComments = append(linearComments, body)
			linearMu.Unlock()
			_, _ = w.Write([]byte(`{"data":{"commentUpdate":{"success":true,"comment":{"id":"cmt_1"}}}}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":{"viewer":{"id":"v1"}}}`))
	}))
	t.Cleanup(linearSrv.Close)

	slackCli := slack.New()
	slackCli.BaseURL = slackSrv.URL
	slackCli.HTTP = slackSrv.Client()
	linearCli := linear.New()
	linearCli.BaseURL = linearSrv.URL
	linearCli.HTTP = linearSrv.Client()
	srv := &Server{Store: st, PublicURL: "https://bugs.example.com", Frontend: "https://bugs.example.com", Slack: slackCli, Linear: linearCli}
	h := srv.Handler()
	if code, body := postStore(h, dsnID, pub, sec); code != http.StatusOK {
		t.Fatalf("ingest: %d %s", code, body)
	}

	org, err := st.GetOrg(ctx, owner.OrganisationID)
	if err != nil {
		t.Fatal(err)
	}
	token, ch, key := "xoxb-test", "#alerts", "lin_api_e2e"
	if _, err := st.UpdateOrg(ctx, org.ID, org.Name, org.DefaultProjectID, &key, org.LinearTeamID, org.LinearTeamName, &token, &ch, false, false, false, true, true, nil); err != nil {
		t.Fatal(err)
	}
	issue, err := st.GetIssue(ctx, owner, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SaveIssueSlackMessage(ctx, issue.ID, "C123", "123.456"); err != nil {
		t.Fatal(err)
	}
	if err := st.ClaimLinearIssue(ctx, owner.OrganisationID, issue.ID, "pending:1"); err != nil {
		t.Fatal(err)
	}
	if err := st.CompleteLinearIssue(ctx, owner.OrganisationID, issue.ID, "pending:1", "iss_1", "https://linear.app/e2e/issue/ENG-1/title"); err != nil {
		t.Fatal(err)
	}

	cookies := loginCookies(t, h, store.AdminEmail, "password12")
	code, createdBody := commentJSON(h, cookies, http.MethodPost, "/api/issues/APP-1/comments", `{"body":"Looked at the stack"}`)
	if code != http.StatusCreated {
		t.Fatalf("create: %d %s", code, createdBody)
	}
	var created store.HistoryEntry
	if err := json.Unmarshal([]byte(createdBody), &created); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for {
		slackMu.Lock()
		n := len(slackPosts)
		slackMu.Unlock()
		linearMu.Lock()
		m := len(linearComments)
		linearMu.Unlock()
		if n > 0 && m > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("outbound missing slack=%d linear=%d", n, m)
		}
		time.Sleep(20 * time.Millisecond)
	}
	slackMu.Lock()
	post := slackPosts[0]
	slackMu.Unlock()
	if post["thread_ts"] != "123.456" {
		t.Fatalf("slack thread %#v", post)
	}
	text, _ := post["text"].(string)
	if !strings.Contains(text, "Looked at the stack") {
		t.Fatalf("slack text %q", text)
	}
	linearMu.Lock()
	cmt := linearComments[0]
	linearMu.Unlock()
	raw, _ := json.Marshal(cmt)
	if !strings.Contains(string(raw), "From Owner (admin@bugdocket) via Bugdocket") || !strings.Contains(string(raw), "Looked at the stack") || !strings.Contains(string(raw), "iss_1") {
		t.Fatalf("linear comment %s", raw)
	}

	if code, body := commentJSON(h, cookies, http.MethodPatch, "/api/issues/APP-1/comments/"+created.ID, `{"body":"Looked again"}`); code != http.StatusOK {
		t.Fatalf("edit: %d %s", code, body)
	}
	deadline = time.Now().Add(3 * time.Second)
	for {
		slackMu.Lock()
		n := len(slackPosts)
		slackMu.Unlock()
		linearMu.Lock()
		m := len(linearComments)
		linearMu.Unlock()
		if n > 1 && m > 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("edit outbound missing slack=%d linear=%d", n, m)
		}
		time.Sleep(20 * time.Millisecond)
	}
	slackMu.Lock()
	editPost := slackPosts[1]
	slackMu.Unlock()
	if editPost["thread_ts"] != "123.456" {
		t.Fatalf("edit slack thread %#v", editPost)
	}
	editText, _ := editPost["text"].(string)
	if !strings.Contains(editText, "Comment edited") || !strings.Contains(editText, "Looked again") {
		t.Fatalf("edit slack text %q", editText)
	}
	linearMu.Lock()
	updated := linearComments[1]
	linearMu.Unlock()
	raw, _ = json.Marshal(updated)
	if !strings.Contains(string(raw), "commentUpdate") || !strings.Contains(string(raw), "cmt_1") || !strings.Contains(string(raw), "Looked again") || !strings.Contains(string(raw), "From Owner (admin@bugdocket) via Bugdocket") {
		t.Fatalf("linear update %s", raw)
	}
}

func loginCookies(t *testing.T, h http.Handler, email, password string) []*http.Cookie {
	t.Helper()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(fmt.Sprintf(`{"email":%q,"password":%q}`, email, password)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://bugs.example.com")
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("login %s: %d %s", email, w.Code, w.Body.String())
	}
	return w.Result().Cookies()
}

func commentJSON(h http.Handler, cookies []*http.Cookie, method, path, body string) (int, string) {
	w := httptest.NewRecorder()
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Origin", "https://bugs.example.com")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	h.ServeHTTP(w, req)
	return w.Code, w.Body.String()
}
