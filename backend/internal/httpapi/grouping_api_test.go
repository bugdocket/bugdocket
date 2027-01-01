package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bugdocket/internal/store"
)

func TestGroupingRulesOwnerCRUDAndMemberForbidden(t *testing.T) {
	h, st, owner := groupingAPIServer(t)
	ownerCookie := loginCookie(t, h, store.AdminEmail, "password12")

	if code, _ := groupingJSON(t, h, http.MethodGet, "/api/grouping-rewrite-rules", "", nil); code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated list: %d", code)
	}

	code, body := groupingJSON(t, h, http.MethodPost, "/api/grouping-rewrite-rules", ownerCookie, map[string]any{
		"name": "booking ids", "pattern": `booking <hex>`, "replacement": "booking", "enabled": true,
	})
	if code != http.StatusCreated {
		t.Fatalf("create rewrite: %d %s", code, body)
	}
	var rewrite store.GroupingRewriteRule
	if err := json.Unmarshal([]byte(body), &rewrite); err != nil {
		t.Fatal(err)
	}

	code, body = groupingJSON(t, h, http.MethodPost, "/api/grouping-rewrite-rules", ownerCookie, map[string]any{
		"name": "second", "pattern": `user <num>`, "replacement": "user", "enabled": true,
	})
	if code != http.StatusCreated {
		t.Fatalf("create second rewrite: %d %s", code, body)
	}
	var second store.GroupingRewriteRule
	if err := json.Unmarshal([]byte(body), &second); err != nil {
		t.Fatal(err)
	}

	code, body = groupingJSON(t, h, http.MethodGet, "/api/grouping-rewrite-rules", ownerCookie, nil)
	if code != http.StatusOK {
		t.Fatalf("list rewrite: %d %s", code, body)
	}

	code, body = groupingJSON(t, h, http.MethodPatch, "/api/grouping-rewrite-rules", ownerCookie, map[string]any{
		"ids": []string{second.ID, rewrite.ID},
	})
	if code != http.StatusOK {
		t.Fatalf("reorder rewrite: %d %s", code, body)
	}

	code, body = groupingJSON(t, h, http.MethodPatch, "/api/grouping-rewrite-rules/"+rewrite.ID, ownerCookie, map[string]any{
		"name": "booking ids", "pattern": `booking <hex>`, "replacement": "booking", "enabled": false,
	})
	if code != http.StatusOK {
		t.Fatalf("update rewrite: %d %s", code, body)
	}

	code, body = groupingJSON(t, h, http.MethodPost, "/api/grouping/preview", ownerCookie, map[string]any{
		"message": "booking deadbeef",
	})
	if code != http.StatusOK {
		t.Fatalf("preview: %d %s", code, body)
	}
	var preview store.GroupingPreview
	if err := json.Unmarshal([]byte(body), &preview); err != nil {
		t.Fatal(err)
	}
	if preview.NormalisedMessage != "booking <hex>" || preview.RewriteMessage != "booking <hex>" {
		t.Fatalf("preview after disable %+v", preview)
	}

	long := strings.Repeat("z", 8192) + " 12345678"
	code, body = groupingJSON(t, h, http.MethodPost, "/api/grouping/preview", ownerCookie, map[string]any{
		"message": long,
	})
	if code != http.StatusOK {
		t.Fatalf("preview cap: %d %s", code, body)
	}
	if err := json.Unmarshal([]byte(body), &preview); err != nil {
		t.Fatal(err)
	}
	if preview.NormalisedMessage != strings.Repeat("z", 8192) {
		t.Fatalf("preview cap got %q", preview.NormalisedMessage)
	}

	code, body = groupingJSON(t, h, http.MethodPost, "/api/grouping-rewrite-rules", ownerCookie, map[string]any{
		"name": "bad", "pattern": `(`, "replacement": "", "enabled": true,
	})
	if code != http.StatusBadRequest {
		t.Fatalf("invalid regex: %d %s", code, body)
	}
	code, body = groupingJSON(t, h, http.MethodPost, "/api/grouping-rewrite-rules", ownerCookie, map[string]any{
		"name": "", "pattern": `x`, "replacement": "", "enabled": true,
	})
	if code != http.StatusBadRequest {
		t.Fatalf("empty name: %d %s", code, body)
	}
	listed, err := st.ListGroupingRewriteRules(context.Background(), owner.OrganisationID)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 2 {
		t.Fatalf("invalid create persisted: %d", len(listed))
	}

	code, body = groupingJSON(t, h, http.MethodPost, "/api/grouping-fingerprint-rules", ownerCookie, map[string]any{
		"name": "db down", "enabled": true,
		"conditions":  map[string]any{"all": []map[string]any{{"field": "exception_type", "value": "OperationalError"}}},
		"fingerprint": []string{"db-down"},
		"title":       "Database down",
	})
	if code != http.StatusCreated {
		t.Fatalf("create fingerprint: %d %s", code, body)
	}
	var fp store.GroupingFingerprintRule
	if err := json.Unmarshal([]byte(body), &fp); err != nil {
		t.Fatal(err)
	}
	code, body = groupingJSON(t, h, http.MethodPost, "/api/grouping-fingerprint-rules", ownerCookie, map[string]any{
		"name": "later", "enabled": true,
		"conditions":  map[string]any{"all": []map[string]any{{"field": "message", "value": "*"}}},
		"fingerprint": []string{"later"},
	})
	if code != http.StatusCreated {
		t.Fatalf("create second fingerprint: %d %s", code, body)
	}
	var later store.GroupingFingerprintRule
	if err := json.Unmarshal([]byte(body), &later); err != nil {
		t.Fatal(err)
	}
	code, body = groupingJSON(t, h, http.MethodGet, "/api/grouping-fingerprint-rules", ownerCookie, nil)
	if code != http.StatusOK {
		t.Fatalf("list fingerprint: %d %s", code, body)
	}
	code, body = groupingJSON(t, h, http.MethodPatch, "/api/grouping-fingerprint-rules", ownerCookie, map[string]any{
		"ids": []string{later.ID, fp.ID},
	})
	if code != http.StatusOK {
		t.Fatalf("reorder fingerprint: %d %s", code, body)
	}
	code, body = groupingJSON(t, h, http.MethodPatch, "/api/grouping-fingerprint-rules/"+fp.ID, ownerCookie, map[string]any{
		"name": "db down", "enabled": false,
		"conditions":  map[string]any{"all": []map[string]any{{"field": "exception_type", "value": "OperationalError"}}},
		"fingerprint": []string{"db-down"},
	})
	if code != http.StatusOK {
		t.Fatalf("update fingerprint: %d %s", code, body)
	}
	code, _ = groupingJSON(t, h, http.MethodDelete, "/api/grouping-fingerprint-rules/"+fp.ID, ownerCookie, nil)
	if code != http.StatusOK {
		t.Fatalf("delete fingerprint: %d", code)
	}
	code, _ = groupingJSON(t, h, http.MethodDelete, "/api/grouping-fingerprint-rules/"+later.ID, ownerCookie, nil)
	if code != http.StatusOK {
		t.Fatalf("delete second fingerprint: %d", code)
	}
	code, _ = groupingJSON(t, h, http.MethodDelete, "/api/grouping-rewrite-rules/"+rewrite.ID, ownerCookie, nil)
	if code != http.StatusOK {
		t.Fatalf("delete rewrite: %d", code)
	}

	memberCookie := inviteMemberCookie(t, h, st, owner)
	if code, _ := groupingJSON(t, h, http.MethodGet, "/api/grouping-rewrite-rules", memberCookie, nil); code != http.StatusForbidden {
		t.Fatalf("member list: %d", code)
	}
	if code, _ := groupingJSON(t, h, http.MethodPost, "/api/grouping-rewrite-rules", memberCookie, map[string]any{
		"name": "nope", "pattern": `x`, "replacement": "", "enabled": true,
	}); code != http.StatusForbidden {
		t.Fatalf("member create: %d", code)
	}
	if code, _ := groupingJSON(t, h, http.MethodPost, "/api/grouping-fingerprint-rules", memberCookie, map[string]any{
		"name": "nope", "enabled": true,
		"conditions":  map[string]any{"all": []map[string]any{{"field": "message", "value": "*"}}},
		"fingerprint": []string{"x"},
	}); code != http.StatusForbidden {
		t.Fatalf("member fingerprint create: %d", code)
	}
}

func groupingAPIServer(t *testing.T) (http.Handler, *store.Store, store.User) {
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
	srv := &Server{Store: st, PublicURL: "https://bugs.example.com", Frontend: "https://bugs.example.com"}
	return srv.Handler(), st, user
}

func loginCookie(t *testing.T, h http.Handler, email, password string) string {
	t.Helper()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader([]byte(`{"email":"`+email+`","password":"`+password+`"}`)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://bugs.example.com")
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("login %s: %d %s", email, w.Code, w.Body.String())
	}
	for _, c := range w.Result().Cookies() {
		if c.Name == "bugdocket_session" {
			return c.Value
		}
	}
	t.Fatal("missing session cookie")
	return ""
}

func inviteMemberCookie(t *testing.T, h http.Handler, st *store.Store, owner store.User) string {
	t.Helper()
	teams, err := st.ListTeams(context.Background(), owner.OrganisationID, false)
	if err != nil || len(teams) == 0 {
		t.Fatalf("teams: %v", err)
	}
	inv, err := st.CreateInvite(context.Background(), owner.OrganisationID, owner.ID, "member@example.com", "member", []string{teams[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.AcceptInvite(context.Background(), inv.Token, "member-pass-1"); err != nil {
		t.Fatal(err)
	}
	return loginCookie(t, h, "member@example.com", "member-pass-1")
}

func groupingJSON(t *testing.T, h http.Handler, method, path, cookie string, body any) (int, string) {
	t.Helper()
	var rdr *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rdr = bytes.NewReader(raw)
	} else {
		rdr = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, rdr)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://bugs.example.com")
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: "bugdocket_session", Value: cookie})
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w.Code, w.Body.String()
}
