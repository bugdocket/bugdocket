package httpapi

import (
	"encoding/json"
	"testing"
	"time"
)

func TestOptionalJSONString(t *testing.T) {
	t.Parallel()
	val, set, err := optionalJSONString(nil)
	if err != nil || set || val != nil {
		t.Fatalf("missing: %v %v %v", val, set, err)
	}
	val, set, err = optionalJSONString(json.RawMessage("null"))
	if err != nil || !set || val != nil {
		t.Fatalf("null: %v %v %v", val, set, err)
	}
	val, set, err = optionalJSONString(json.RawMessage(`"abc"`))
	if err != nil || !set || val == nil || *val != "abc" {
		t.Fatalf("string: %v %v %v", val, set, err)
	}
	if _, _, err := optionalJSONString(json.RawMessage(`1`)); err == nil {
		t.Fatal("expected invalid json string")
	}
}

func TestIssuePatchBody(t *testing.T) {
	t.Parallel()
	status := "resolved"
	p, err := (issuePatchBody{Status: &status}).patch()
	if err != nil || p.Status == nil || *p.Status != "resolved" || p.HasAssignee || p.HasProject {
		t.Fatalf("%+v %v", p, err)
	}
	p, err = (issuePatchBody{AssigneeID: json.RawMessage("null")}).patch()
	if err != nil || !p.HasAssignee || p.AssigneeID != nil {
		t.Fatalf("clear assignee %+v %v", p, err)
	}
	until := time.Now().UTC().Add(time.Hour).Format(time.RFC3339)
	muted := "muted"
	p, err = (issuePatchBody{Status: &muted, MutedUntil: &until}).patch()
	if err != nil || p.MutedUntil == nil {
		t.Fatalf("mute %+v %v", p, err)
	}
	if _, err := (issuePatchBody{AssigneeID: json.RawMessage(`1`)}).patch(); err == nil {
		t.Fatal("bad assignee")
	}
}
