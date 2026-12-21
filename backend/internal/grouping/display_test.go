package grouping

import "testing"

func TestDeducedTagsPrefersEmailThenIDThenUsername(t *testing.T) {
	t.Parallel()
	email := DeducedTags(ParsedEvent{Raw: map[string]any{
		"user": map[string]any{"email": "dev@localhost", "id": "7", "username": "dev"},
	}})
	if email["user"] != "dev@localhost" {
		t.Fatalf("email %#v", email)
	}
	id := DeducedTags(ParsedEvent{Raw: map[string]any{
		"user": map[string]any{"id": "7", "username": "dev"},
	}})
	if id["user"] != "7" {
		t.Fatalf("id %#v", id)
	}
	name := DeducedTags(ParsedEvent{Raw: map[string]any{
		"user": map[string]any{"username": "dev"},
	}})
	if name["user"] != "dev" {
		t.Fatalf("username %#v", name)
	}
}

func TestDeducedTagsHandledAndContexts(t *testing.T) {
	t.Parallel()
	handled := false
	got := DeducedTags(ParsedEvent{
		Environment: "production",
		Release:     "1.2.0",
		Level:       "error",
		Handled:     &handled,
		Tags:        map[string]string{"service": "billing", "": "skip", "empty": ""},
		Raw: map[string]any{
			"logger":      "app",
			"server_name": "web-1",
			"transaction": "checkout",
			"request":     map[string]any{"url": "https://example.org/pay?x=1"},
			"contexts": map[string]any{
				"browser": map[string]any{"name": "Chrome", "version": "120"},
				"os":      map[string]any{"name": "macOS"},
			},
		},
	})
	if got["service"] != "billing" || got["environment"] != "production" || got["handled"] != "false" {
		t.Fatalf("%#v", got)
	}
	if got["release"] != "1.2.0" || got["level"] != "error" || got["logger"] != "app" {
		t.Fatalf("%#v", got)
	}
	if got["server_name"] != "web-1" || got["transaction"] != "checkout" {
		t.Fatalf("%#v", got)
	}
	if got["url"] != "https://example.org/pay" || got["browser"] != "Chrome 120" || got["os"] != "macOS" {
		t.Fatalf("%#v", got)
	}
	if _, ok := got[""]; ok {
		t.Fatal("empty tag key")
	}
	if _, ok := got["empty"]; ok {
		t.Fatal("empty tag value")
	}
}
