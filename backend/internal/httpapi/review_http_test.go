package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bugdocket/internal/store"

	"github.com/jackc/pgx/v5"
)

func TestLoginLockoutAndTrustedProxyNone(t *testing.T) {
	h, _, _ := groupingAPIServer(t)
	for i := 0; i < 10; i++ {
		if code, _ := postLoginOrigin(h, "https://bugs.example.com", "admin@bugdocket", "wrong-password"); code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: %d", i, code)
		}
	}
	if code, body := postLoginOrigin(h, "https://bugs.example.com", "admin@bugdocket", "wrong-password"); code != http.StatusTooManyRequests || !strings.Contains(body, "too many attempts") {
		t.Fatalf("lockout: %d %s", code, body)
	}

	t.Setenv("TRUSTED_PROXIES", "none")
	h2, _, _ := groupingAPIServer(t)
	for i := 0; i < 10; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"email":"admin@bugdocket","password":"wrong-password"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "https://bugs.example.com")
		req.Header.Set("X-Forwarded-For", fmt.Sprintf("203.0.113.%d", i+1))
		req.RemoteAddr = "192.168.1.20:1234"
		h2.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("spoof attempt %d: %d %s", i, w.Code, w.Body.String())
		}
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"email":"admin@bugdocket","password":"wrong-password"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://bugs.example.com")
	req.Header.Set("X-Forwarded-For", "203.0.113.99")
	req.RemoteAddr = "192.168.1.20:1234"
	h2.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("trusted none still used forwarded ip: %d %s", w.Code, w.Body.String())
	}
}

func TestSetupValidationHTTP(t *testing.T) {
	h, cookie := setupSession(t)
	for _, key := range []string{"A", "APP-1", "PAYMENTS"} {
		code, body := groupingJSON(t, h, http.MethodPost, "/api/setup", cookie, map[string]any{
			"name": "Owner", "password": "password12", "org_name": "Acme",
			"team_name": "Engineering", "project_name": "App", "project_key": key,
		})
		if code != http.StatusBadRequest || !strings.Contains(body, "Key must be 2–6 characters") {
			t.Fatalf("key %s: %d %s", key, code, body)
		}
	}
	code, body := groupingJSON(t, h, http.MethodPost, "/api/setup", cookie, map[string]any{
		"name": "Owner", "password": strings.Repeat("a", 73), "org_name": "Acme",
		"team_name": "Engineering", "project_name": "App", "project_key": "APP",
	})
	if code != http.StatusBadRequest || !strings.Contains(body, "Password must be at most 72 characters.") {
		t.Fatalf("long password: %d %s", code, body)
	}
}

func TestMemberOnboardingUsersAndInvites(t *testing.T) {
	h, st, owner := groupingAPIServer(t)
	teams, err := st.ListTeams(context.Background(), owner.OrganisationID, false)
	if err != nil || len(teams) == 0 {
		t.Fatal(err)
	}
	if _, err := st.CreateInvite(context.Background(), owner.OrganisationID, owner.ID, "noteam@example.com", "member", nil); err == nil || !strings.Contains(err.Error(), "Choose at least one team for this member.") {
		t.Fatalf("no teams: %v", err)
	}
	ownerCookie := loginCookie(t, h, store.AdminEmail, "password12")
	if code, body := groupingJSON(t, h, http.MethodPost, "/api/invites", ownerCookie, map[string]any{
		"email": "http-noteam@example.com", "role": "member", "team_ids": []string{},
	}); code != http.StatusBadRequest || !strings.Contains(body, "Choose at least one team for this member.") {
		t.Fatalf("http no teams: %d %s", code, body)
	}
	if code, body := groupingJSON(t, h, http.MethodPost, "/api/invites", ownerCookie, map[string]any{
		"email": "http-missing@example.com", "role": "member", "team_ids": []string{"00000000-0000-0000-0000-000000000001"},
	}); code != http.StatusBadRequest || !strings.Contains(body, "That team is missing or archived. Choose a live team.") {
		t.Fatalf("http missing team: %d %s", code, body)
	}
	if code, body := groupingJSON(t, h, http.MethodPost, "/api/invites", ownerCookie, map[string]any{
		"email": "http-owner@example.com", "role": "owner",
	}); code != http.StatusCreated {
		t.Fatalf("owner invite: %d %s", code, body)
	}
	inv, err := st.CreateInvite(context.Background(), owner.OrganisationID, owner.ID, "member@example.com", "member", []string{teams[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.AcceptInvite(context.Background(), inv.Token, "member-pass-1"); err != nil {
		t.Fatal(err)
	}
	memberCookie := loginCookie(t, h, "member@example.com", "member-pass-1")
	code, body := groupingJSON(t, h, http.MethodGet, "/api/bootstrap", memberCookie, nil)
	if code != http.StatusOK {
		t.Fatalf("bootstrap: %d %s", code, body)
	}
	var boot struct {
		NeedsOnboarding bool `json:"needs_onboarding"`
	}
	if err := json.Unmarshal([]byte(body), &boot); err != nil {
		t.Fatal(err)
	}
	if boot.NeedsOnboarding {
		t.Fatal("member still needs onboarding")
	}
	if code, _ := groupingJSON(t, h, http.MethodPatch, "/api/onboarding", memberCookie, map[string]any{"step": "teams"}); code != http.StatusForbidden {
		t.Fatalf("member patch onboarding: %d", code)
	}
	if code, _ := groupingJSON(t, h, http.MethodPost, "/api/onboarding/complete", memberCookie, nil); code != http.StatusForbidden {
		t.Fatalf("member complete: %d", code)
	}

	code, body = groupingJSON(t, h, http.MethodGet, "/api/users", memberCookie, nil)
	if code != http.StatusOK {
		t.Fatalf("member users: %d %s", code, body)
	}
	var members []map[string]any
	if err := json.Unmarshal([]byte(body), &members); err != nil || len(members) == 0 {
		t.Fatalf("member list: %s %v", body, err)
	}
	for _, u := range members {
		if _, ok := u["role"]; ok {
			t.Fatalf("member directory leaked role: %s", body)
		}
		if _, ok := u["disabled"]; ok {
			t.Fatalf("member directory leaked disabled: %s", body)
		}
		if _, ok := u["team_ids"]; ok {
			t.Fatalf("member directory leaked teams: %s", body)
		}
		if u["email"] == nil || u["name"] == nil || u["id"] == nil {
			t.Fatalf("member directory missing identity: %s", body)
		}
	}
	if code, _ := groupingJSON(t, h, http.MethodGet, "/api/users/"+owner.ID, memberCookie, nil); code != http.StatusForbidden {
		t.Fatalf("member get user: %d", code)
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/users/"+owner.ID+"/avatar", nil)
	req.AddCookie(&http.Cookie{Name: "bugdocket_session", Value: memberCookie})
	h.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound && w.Code != http.StatusOK {
		t.Fatalf("member avatar: %d %s", w.Code, w.Body.String())
	}
	code, body = groupingJSON(t, h, http.MethodGet, "/api/users", ownerCookie, nil)
	if code != http.StatusOK || !strings.Contains(body, `"role"`) {
		t.Fatalf("owner users: %d %s", code, body)
	}

	reuse, err := st.CreateInvite(context.Background(), owner.OrganisationID, owner.ID, "reuse@example.com", "member", []string{teams[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	if code, body := groupingJSON(t, h, http.MethodPost, "/api/invites/"+reuse.Token, "", map[string]any{"password": "reuse-pass-1"}); code != http.StatusOK {
		t.Fatalf("accept: %d %s", code, body)
	}
	if code, body := groupingJSON(t, h, http.MethodPost, "/api/invites/"+reuse.Token, "", map[string]any{"password": "reuse-pass-1"}); code != http.StatusConflict || !strings.Contains(body, "invite is no longer valid") {
		t.Fatalf("reuse: %d %s", code, body)
	}
}

func TestInviteExistingPasswordLockout(t *testing.T) {
	h, st, owner := groupingAPIServer(t)
	teams, err := st.ListTeams(context.Background(), owner.OrganisationID, false)
	if err != nil || len(teams) == 0 {
		t.Fatal(err)
	}
	inv, err := st.CreateInvite(context.Background(), owner.OrganisationID, owner.ID, "member@example.com", "member", []string{teams[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.AcceptInvite(context.Background(), inv.Token, "member-pass-1"); err != nil {
		t.Fatal(err)
	}
	users, err := st.ListUsers(context.Background(), owner.OrganisationID)
	if err != nil {
		t.Fatal(err)
	}
	var memberID string
	for _, u := range users {
		if u.Email == "member@example.com" {
			memberID = u.ID
		}
	}
	disabled := true
	if _, err := st.UpdateUser(context.Background(), owner.OrganisationID, memberID, nil, &disabled, nil); err != nil {
		t.Fatal(err)
	}
	exist, err := st.CreateInvite(context.Background(), owner.OrganisationID, owner.ID, "member@example.com", "member", []string{teams[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		code, _ := groupingJSON(t, h, http.MethodPost, "/api/invites/"+exist.Token, "", map[string]any{"password": "wrong-password"})
		if code != http.StatusUnauthorized {
			t.Fatalf("invite guess %d: %d", i, code)
		}
	}
	code, body := groupingJSON(t, h, http.MethodPost, "/api/invites/"+exist.Token, "", map[string]any{"password": "wrong-password"})
	if code != http.StatusTooManyRequests || !strings.Contains(body, "too many attempts") {
		t.Fatalf("invite lockout: %d %s", code, body)
	}
}

func TestInviteOriginAndExpiry(t *testing.T) {
	h, st, owner := groupingAPIServer(t)
	teams, err := st.ListTeams(context.Background(), owner.OrganisationID, false)
	if err != nil {
		t.Fatal(err)
	}
	inv, err := st.CreateInvite(context.Background(), owner.OrganisationID, owner.ID, "origin@example.com", "member", []string{teams[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/invites/"+inv.Token, strings.NewReader(`{"password":"origin-pass"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://evil.example")
	h.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "This request did not come from the bugdocket site") {
		t.Fatalf("invite origin: %d %s", w.Code, w.Body.String())
	}

}

func TestJSONBodyLimits(t *testing.T) {
	h, _, _ := groupingAPIServer(t)
	big := `{"email":"a@b.c","password":"` + strings.Repeat("a", maxJSONBytes) + `"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(big))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://bugs.example.com")
	h.ServeHTTP(w, req)
	if w.Code != http.StatusRequestEntityTooLarge || !strings.Contains(w.Body.String(), "This request is too large. Send a smaller payload.") {
		t.Fatalf("login size: %d %s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://bugs.example.com")
	h.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "The request body is not valid JSON.") {
		t.Fatalf("login json: %d %s", w.Code, w.Body.String())
	}

	cookie := loginCookie(t, h, store.AdminEmail, "password12")
	huge := `{"name":"` + strings.Repeat("a", maxJSONBytes) + `"}`
	if code, body := groupingJSONRaw(t, h, http.MethodPatch, "/api/org", cookie, huge); code != http.StatusRequestEntityTooLarge || !strings.Contains(body, "This request is too large. Send a smaller payload.") {
		t.Fatalf("org size: %d %s", code, body)
	}
	if code, body := groupingJSONRaw(t, h, http.MethodPost, "/api/issues/APP-1/comments", cookie, huge); code != http.StatusRequestEntityTooLarge || !strings.Contains(body, "This request is too large. Send a smaller payload.") {
		t.Fatalf("comment size: %d %s", code, body)
	}

	setupH, setupCookie := setupSession(t)
	if code, body := groupingJSONRaw(t, setupH, http.MethodPost, "/api/setup", setupCookie, huge); code != http.StatusRequestEntityTooLarge || !strings.Contains(body, "This request is too large. Send a smaller payload.") {
		t.Fatalf("setup size: %d %s", code, body)
	}
}

func TestAccountValidationHTTP(t *testing.T) {
	h, _, _ := groupingAPIServer(t)
	cookie := loginCookie(t, h, store.AdminEmail, "password12")
	code, body := groupingJSON(t, h, http.MethodPatch, "/api/me", cookie, map[string]any{"name": "  ", "email": store.AdminEmail})
	if code != http.StatusBadRequest || !strings.Contains(body, "Enter a name.") {
		t.Fatalf("empty name: %d %s", code, body)
	}
	code, body = groupingJSON(t, h, http.MethodPatch, "/api/me", cookie, map[string]any{
		"name": "Owner", "email": store.AdminEmail, "current_password": "password12", "new_password": strings.Repeat("z", 73),
	})
	if code != http.StatusBadRequest || !strings.Contains(body, "Password must be at most 72 characters.") {
		t.Fatalf("long password: %d %s", code, body)
	}
}

func TestOnboardingUnknownAndRepeat(t *testing.T) {
	h, _, _ := groupingAPIServer(t)
	cookie := loginCookie(t, h, store.AdminEmail, "password12")
	if code, _ := groupingJSON(t, h, http.MethodPatch, "/api/onboarding", cookie, map[string]any{"step": "nope"}); code != http.StatusBadRequest {
		t.Fatalf("unknown step: %d", code)
	}
	if code, body := groupingJSON(t, h, http.MethodPost, "/api/onboarding/complete", cookie, nil); code != http.StatusOK {
		t.Fatalf("complete: %d %s", code, body)
	}
	if code, body := groupingJSON(t, h, http.MethodPost, "/api/onboarding/complete", cookie, nil); code != http.StatusOK && code != http.StatusConflict {
		t.Fatalf("complete twice: %d %s", code, body)
	}
}

func postLoginOrigin(h http.Handler, origin, email, password string) (int, string) {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(fmt.Sprintf(`{"email":%q,"password":%q}`, email, password)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", origin)
	h.ServeHTTP(w, req)
	return w.Code, w.Body.String()
}

func groupingJSONRaw(t *testing.T, h http.Handler, method, path, cookie, body string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://bugs.example.com")
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: "bugdocket_session", Value: cookie})
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w.Code, w.Body.String()
}

func setupSession(t *testing.T) (http.Handler, string) {
	t.Helper()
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
	h := (&Server{Store: st, PublicURL: "https://bugs.example.com", Frontend: "https://bugs.example.com"}).Handler()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(fmt.Sprintf(`{"email":%q,"password":%q}`, store.AdminEmail, password)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://bugs.example.com")
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("login: %d %s", w.Code, w.Body.String())
	}
	for _, c := range w.Result().Cookies() {
		if c.Name == "bugdocket_session" {
			return h, c.Value
		}
	}
	t.Fatal("missing cookie")
	return h, ""
}

var expireInviteDB string

func expireInvite(t *testing.T, inviteID string) {
	t.Helper()
	if expireInviteDB == "" {
		t.Fatal("expireInvite needs db url")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, expireInviteDB)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, `UPDATE invites SET expires_at = now() - interval '1 hour' WHERE id = $1`, inviteID); err != nil {
		t.Fatal(err)
	}
}

func TestInviteExpiryHTTP(t *testing.T) {
	t.Setenv("SECRET_KEY", "test-secret-key-not-for-production-use")
	dbURL := migrateTestDatabase(t)
	expireInviteDB = dbURL
	ctx := context.Background()
	st, err := store.Connect(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	created, password, err := st.EnsureAdmin(ctx)
	if err != nil || !created {
		t.Fatalf("admin: %v", err)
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
	h := (&Server{Store: st, PublicURL: "https://bugs.example.com", Frontend: "https://bugs.example.com"}).Handler()
	teams, err := st.ListTeams(ctx, user.OrganisationID, false)
	if err != nil {
		t.Fatal(err)
	}
	inv, err := st.CreateInvite(ctx, user.OrganisationID, user.ID, "exp@example.com", "member", []string{teams[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	expireInvite(t, inv.ID)
	if code, body := groupingJSON(t, h, http.MethodGet, "/api/invites/"+inv.Token, "", nil); code != http.StatusConflict || !strings.Contains(body, "invite is no longer valid") {
		t.Fatalf("expired: %d %s", code, body)
	}
}

func TestInviteRevokeHTTP(t *testing.T) {
	h, st, owner := groupingAPIServer(t)
	cookie := loginCookie(t, h, store.AdminEmail, "password12")
	teams, err := st.ListTeams(context.Background(), owner.OrganisationID, false)
	if err != nil || len(teams) == 0 {
		t.Fatal(err)
	}
	inv, err := st.CreateInvite(context.Background(), owner.OrganisationID, owner.ID, "revoke@example.com", "member", []string{teams[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	if code, body := groupingJSON(t, h, http.MethodDelete, "/api/invites/"+inv.ID, cookie, nil); code != http.StatusOK {
		t.Fatalf("revoke: %d %s", code, body)
	}
	if code, body := groupingJSON(t, h, http.MethodGet, "/api/invites/"+inv.Token, "", nil); code != http.StatusConflict || !strings.Contains(body, "invite is no longer valid") {
		t.Fatalf("preview after revoke: %d %s", code, body)
	}
	if code, body := groupingJSON(t, h, http.MethodPost, "/api/invites/"+inv.Token, "", map[string]any{"password": "revoke-pass-1"}); code != http.StatusConflict || !strings.Contains(body, "invite is no longer valid") {
		t.Fatalf("accept after revoke: %d %s", code, body)
	}
	if code, body := groupingJSON(t, h, http.MethodGet, "/api/invites/missing-token", "", nil); code != http.StatusConflict || !strings.Contains(body, "invite is no longer valid") {
		t.Fatalf("unknown token: %d %s", code, body)
	}
}
