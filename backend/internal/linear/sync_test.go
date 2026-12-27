package linear

import "testing"

func TestStateIDForStatus(t *testing.T) {
	states := []WorkflowState{
		{ID: "todo", Type: "unstarted"},
		{ID: "doing", Type: "started"},
		{ID: "done", Type: "completed"},
		{ID: "nope", Type: "canceled"},
		{ID: "later", Type: "backlog"},
	}
	if got := StateIDForStatus("resolved", states); got != "done" {
		t.Fatalf("resolved %s", got)
	}
	if got := StateIDForStatus("archived", states); got != "nope" {
		t.Fatalf("archived %s", got)
	}
	if got := StateIDForStatus("open", states); got != "todo" {
		t.Fatalf("open %s", got)
	}
	if got := StateIDForStatus("muted", states); got != "" {
		t.Fatalf("muted %s", got)
	}
	if got := StateIDForStatus("open", []WorkflowState{{ID: "later", Type: "backlog"}}); got != "later" {
		t.Fatalf("backlog fallback %s", got)
	}
	if got := OutboundStateID("open", "started", states); got != "" {
		t.Fatalf("open started %s", got)
	}
	if got := OutboundStateID("open", "completed", states); got != "todo" {
		t.Fatalf("reopen %s", got)
	}
	if got := OutboundStateID("resolved", "completed", states); got != "" {
		t.Fatalf("already done %s", got)
	}
	if got := OutboundStateID("muted", "started", states); got != "" {
		t.Fatalf("mute %s", got)
	}
}

func TestUserByEmailIgnoresCase(t *testing.T) {
	users := []User{{ID: "u1", Email: "Mara@Example.com"}}
	got, ok := UserByEmail(users, "mara@example.com")
	if !ok || got.ID != "u1" {
		t.Fatalf("match %+v %v", got, ok)
	}
	if _, ok := UserByEmail(users, "other@example.com"); ok {
		t.Fatal("unexpected match")
	}
}

func TestLinearDone(t *testing.T) {
	if !LinearDone("completed") || !LinearDone("canceled") || LinearDone("started") {
		t.Fatal("done types")
	}
	if !BugdocketDone("resolved") || !BugdocketDone("archived") || BugdocketDone("open") || BugdocketDone("muted") {
		t.Fatal("bugdocket done")
	}
}
