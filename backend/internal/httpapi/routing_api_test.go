package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"bugdocket/internal/store"
)

func TestRoutingRulesOwnerCRUDAndMemberForbidden(t *testing.T) {
	h, st, owner := groupingAPIServer(t)
	ownerCookie := loginCookie(t, h, store.AdminEmail, "password12")
	memberCookie := inviteMemberCookie(t, h, st, owner)

	projects, err := st.ListProjects(t.Context(), owner, false)
	if err != nil || len(projects) == 0 {
		t.Fatalf("projects %v %v", projects, err)
	}
	projectID := projects[0].ID

	if code, _ := groupingJSON(t, h, http.MethodGet, "/api/routing-rules", "", nil); code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated list: %d", code)
	}
	if code, _ := groupingJSON(t, h, http.MethodGet, "/api/routing-rules", memberCookie, nil); code != http.StatusForbidden {
		t.Fatalf("member list: %d", code)
	}

	code, body := groupingJSON(t, h, http.MethodPost, "/api/routing-rules", ownerCookie, map[string]any{
		"name": "staging to app", "project_id": projectID, "enabled": true,
		"conditions": map[string]any{"all": []map[string]any{{"field": "environment", "op": "eq", "value": "staging"}}},
	})
	if code != http.StatusCreated {
		t.Fatalf("create: %d %s", code, body)
	}
	var first store.RoutingRule
	if err := json.Unmarshal([]byte(body), &first); err != nil {
		t.Fatal(err)
	}

	code, body = groupingJSON(t, h, http.MethodPost, "/api/routing-rules", ownerCookie, map[string]any{
		"name": "billing", "project_id": projectID, "enabled": true,
		"conditions": map[string]any{"all": []map[string]any{{"field": "tag", "key": "service", "op": "eq", "value": "billing"}}},
	})
	if code != http.StatusCreated {
		t.Fatalf("create second: %d %s", code, body)
	}
	var second store.RoutingRule
	if err := json.Unmarshal([]byte(body), &second); err != nil {
		t.Fatal(err)
	}

	code, body = groupingJSON(t, h, http.MethodGet, "/api/routing-rules", ownerCookie, nil)
	if code != http.StatusOK {
		t.Fatalf("list: %d %s", code, body)
	}
	var listed []store.RoutingRule
	if err := json.Unmarshal([]byte(body), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed) != 2 || listed[0].ID != first.ID || listed[1].ID != second.ID {
		t.Fatalf("list order %+v", listed)
	}

	code, body = groupingJSON(t, h, http.MethodGet, "/api/routing-rules/"+first.ID, ownerCookie, nil)
	if code != http.StatusOK {
		t.Fatalf("get: %d %s", code, body)
	}
	var got store.RoutingRule
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != first.ID || got.Name != "staging to app" || got.ProjectID != projectID {
		t.Fatalf("get %+v", got)
	}

	code, body = groupingJSON(t, h, http.MethodPatch, "/api/routing-rules", ownerCookie, map[string]any{
		"ids": []string{second.ID, first.ID},
	})
	if code != http.StatusOK {
		t.Fatalf("reorder: %d %s", code, body)
	}
	code, body = groupingJSON(t, h, http.MethodGet, "/api/routing-rules", ownerCookie, nil)
	if code != http.StatusOK {
		t.Fatalf("list after reorder: %d %s", code, body)
	}
	if err := json.Unmarshal([]byte(body), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed) != 2 || listed[0].ID != second.ID || listed[1].ID != first.ID {
		t.Fatalf("reordered %+v", listed)
	}

	code, body = groupingJSON(t, h, http.MethodPatch, "/api/routing-rules/"+first.ID, ownerCookie, map[string]any{
		"name": "staging app", "project_id": projectID, "enabled": false,
		"conditions": map[string]any{"all": []map[string]any{{"field": "environment", "op": "eq", "value": "staging"}}},
	})
	if code != http.StatusOK {
		t.Fatalf("update: %d %s", code, body)
	}

	code, body = groupingJSON(t, h, http.MethodDelete, "/api/routing-rules/"+first.ID, ownerCookie, nil)
	if code != http.StatusOK {
		t.Fatalf("delete: %d %s", code, body)
	}
	if code, _ := groupingJSON(t, h, http.MethodGet, "/api/routing-rules/"+first.ID, ownerCookie, nil); code != http.StatusNotFound {
		t.Fatalf("get deleted: %d", code)
	}
	if code, _ := groupingJSON(t, h, http.MethodPost, "/api/routing-rules", memberCookie, map[string]any{
		"name": "nope", "project_id": projectID, "enabled": true,
		"conditions": map[string]any{"all": []map[string]any{{"field": "environment", "value": "staging"}}},
	}); code != http.StatusForbidden {
		t.Fatalf("member create: %d", code)
	}
}
