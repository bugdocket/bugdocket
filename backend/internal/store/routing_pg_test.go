package store

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestRoutingRuleCRUDAndValidation(t *testing.T) {
	in := setupInstall(t)
	pay, err := in.store.CreateProject(in.ctx, in.user.OrganisationID, in.team("Engineering").ID, "Payments", "PAY")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.CreateRoutingRule(in.ctx, in.user.OrganisationID, "  ", pay.ID, true,
		json.RawMessage(`{"all":[{"field":"environment","value":"staging"}]}`)); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("empty name: %v", err)
	}
	if _, err := in.store.CreateRoutingRule(in.ctx, in.user.OrganisationID, "bad", pay.ID, true,
		json.RawMessage(`{"all":[]}`)); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("empty conditions: %v", err)
	}
	if _, err := in.store.CreateRoutingRule(in.ctx, in.user.OrganisationID, "bad op", pay.ID, true,
		json.RawMessage(`{"all":[{"field":"environment","op":"neq","value":"staging"}]}`)); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("bad op: %v", err)
	}

	first, err := in.store.CreateRoutingRule(in.ctx, in.user.OrganisationID, "staging to pay", pay.ID, true,
		json.RawMessage(`{"all":[{"field":"environment","op":"eq","value":"staging"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	second, err := in.store.CreateRoutingRule(in.ctx, in.user.OrganisationID, "billing tag", pay.ID, true,
		json.RawMessage(`{"all":[{"field":"tag","key":"service","value":"billing"}]}`))
	if err != nil {
		t.Fatal(err)
	}

	list, err := in.store.ListRoutingRules(in.ctx, in.user.OrganisationID)
	if err != nil || len(list) != 2 || list[0].ID != first.ID || list[1].ID != second.ID {
		t.Fatalf("list %+v %v", list, err)
	}
	got, err := in.store.GetRoutingRule(in.ctx, in.user.OrganisationID, first.ID)
	if err != nil || got.Name != "staging to pay" {
		t.Fatalf("get %+v %v", got, err)
	}

	updated, err := in.store.UpdateRoutingRule(in.ctx, in.user.OrganisationID, first.ID, "staging pay", pay.ID, false,
		json.RawMessage(`{"all":[{"field":"environment","value":"staging"}]}`))
	if err != nil || updated.Enabled || updated.Name != "staging pay" {
		t.Fatalf("update %+v %v", updated, err)
	}
	if err := in.store.ReorderRoutingRules(in.ctx, in.user.OrganisationID, []string{second.ID, first.ID}); err != nil {
		t.Fatal(err)
	}
	list, err = in.store.ListRoutingRules(in.ctx, in.user.OrganisationID)
	if err != nil || list[0].ID != second.ID {
		t.Fatalf("reordered %+v %v", list, err)
	}
	if err := in.store.DeleteRoutingRule(in.ctx, in.user.OrganisationID, first.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.GetRoutingRule(in.ctx, in.user.OrganisationID, first.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted get: %v", err)
	}
	if err := in.store.DeleteRoutingRule(in.ctx, in.user.OrganisationID, first.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete: %v", err)
	}
}

func TestIngestRoutingFirstMatchDefaultAndDisabled(t *testing.T) {
	in := setupInstall(t)
	pay, err := in.store.CreateProject(in.ctx, in.user.OrganisationID, in.team("Engineering").ID, "Payments", "PAY")
	if err != nil {
		t.Fatal(err)
	}
	web, err := in.store.CreateProject(in.ctx, in.user.OrganisationID, in.team("Engineering").ID, "Web", "WEB")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.CreateRoutingRule(in.ctx, in.user.OrganisationID, "disabled staging", web.ID, false,
		json.RawMessage(`{"all":[{"field":"environment","value":"staging"}]}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.CreateRoutingRule(in.ctx, in.user.OrganisationID, "staging to pay", pay.ID, true,
		json.RawMessage(`{"all":[{"field":"environment","value":"staging"}]}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.CreateRoutingRule(in.ctx, in.user.OrganisationID, "later catch-all", web.ID, true,
		json.RawMessage(`{"all":[{"field":"environment","value":"staging"}]}`)); err != nil {
		t.Fatal(err)
	}

	in.ingest(eventJSON(t, map[string]any{"environment": "staging"}))
	if got := in.issue("PAY-1"); got.ProjectKey == nil || *got.ProjectKey != "PAY" {
		t.Fatalf("routed %#v", got)
	}
	in.ingest(eventJSON(t, map[string]any{
		"environment": "production",
		"exception":   exceptionValues("KeyError", "missing"),
	}))
	if got := in.issue("APP-1"); got.ProjectKey == nil || *got.ProjectKey != "APP" {
		t.Fatalf("default %#v", got)
	}
}

func TestIngestRoutingSkipsArchivedDestination(t *testing.T) {
	in := setupInstall(t)
	pay, err := in.store.CreateProject(in.ctx, in.user.OrganisationID, in.team("Engineering").ID, "Payments", "PAY")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.CreateRoutingRule(in.ctx, in.user.OrganisationID, "staging to pay", pay.ID, true,
		json.RawMessage(`{"all":[{"field":"environment","value":"staging"}]}`)); err != nil {
		t.Fatal(err)
	}
	if err := in.store.ArchiveProject(in.ctx, in.user.OrganisationID, pay.ID); err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, map[string]any{"environment": "staging"}))
	if got := in.issue("APP-1"); got.ProjectKey == nil || *got.ProjectKey != "APP" {
		t.Fatalf("archived dest should fall through: %#v", got)
	}
}

func TestIngestRoutingKeyAndTag(t *testing.T) {
	in := setupInstall(t)
	pay, err := in.store.CreateProject(in.ctx, in.user.OrganisationID, in.team("Engineering").ID, "Payments", "PAY")
	if err != nil {
		t.Fatal(err)
	}
	keys, err := in.store.ListIngestKeys(in.ctx, in.user.OrganisationID, "http://127.0.0.1:8080", "")
	if err != nil || len(keys) == 0 {
		t.Fatalf("keys %v %v", keys, err)
	}
	if _, err := in.store.CreateRoutingRule(in.ctx, in.user.OrganisationID, "key and tag", pay.ID, true,
		json.RawMessage(`{"all":[{"field":"ingest_key_id","value":"`+keys[0].ID+`"},{"field":"tag","key":"service","value":"billing"}]}`)); err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, map[string]any{"tags": map[string]any{"service": "billing"}}))
	if got := in.issue("PAY-1"); got.Count != 1 {
		t.Fatalf("pay %#v", got)
	}
	in.ingest(eventJSON(t, map[string]any{
		"tags":      map[string]any{"service": "web"},
		"exception": exceptionValues("KeyError", "x"),
	}))
	if got := in.issue("APP-1"); got.Count != 1 {
		t.Fatalf("app %#v", got)
	}
}
