package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"bugdocket/internal/store"
)

func TestPatchMeIssuePreview(t *testing.T) {
	h, _, _ := groupingAPIServer(t)
	cookie := loginCookie(t, h, store.AdminEmail, "password12")

	code, body := groupingJSON(t, h, http.MethodGet, "/api/me", cookie, nil)
	if code != http.StatusOK {
		t.Fatalf("get me: %d %s", code, body)
	}
	var me store.User
	if err := json.Unmarshal([]byte(body), &me); err != nil {
		t.Fatal(err)
	}
	if !me.IssuePreview {
		t.Fatal("default issue_preview")
	}

	code, body = groupingJSON(t, h, http.MethodPatch, "/api/me", cookie, map[string]any{
		"issue_preview": false,
	})
	if code != http.StatusOK {
		t.Fatalf("patch preview: %d %s", code, body)
	}
	if err := json.Unmarshal([]byte(body), &me); err != nil {
		t.Fatal(err)
	}
	if me.IssuePreview {
		t.Fatal("issue_preview still true")
	}

	code, body = groupingJSON(t, h, http.MethodGet, "/api/bootstrap", cookie, nil)
	if code != http.StatusOK {
		t.Fatalf("bootstrap: %d %s", code, body)
	}
	var boot struct {
		User *store.User `json:"user"`
	}
	if err := json.Unmarshal([]byte(body), &boot); err != nil {
		t.Fatal(err)
	}
	if boot.User == nil || boot.User.IssuePreview {
		t.Fatalf("bootstrap preview %+v", boot.User)
	}

	code, body = groupingJSON(t, h, http.MethodPatch, "/api/me", cookie, map[string]any{
		"name":  me.Name,
		"email": "other@example.com",
	})
	if code != http.StatusBadRequest {
		t.Fatalf("email without password: %d %s", code, body)
	}
}
