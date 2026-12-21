package store

import (
	"testing"

	"bugdocket/internal/grouping"
)

func TestMatchRule(t *testing.T) {
	t.Parallel()
	ev := grouping.ParsedEvent{Environment: "staging", Tags: map[string]string{"service": "billing"}}
	cases := []struct {
		name string
		raw  string
		key  string
		want bool
	}{
		{"environment eq", `{"all":[{"field":"environment","op":"eq","value":"staging"}]}`, "k1", true},
		{"environment fold", `{"all":[{"field":"environment","value":"Staging"}]}`, "k1", true},
		{"environment miss", `{"all":[{"field":"environment","op":"eq","value":"production"}]}`, "k1", false},
		{"tag", `{"all":[{"field":"tag","key":"service","value":"billing"}]}`, "k1", true},
		{"tag miss", `{"all":[{"field":"tag","key":"service","value":"web"}]}`, "k1", false},
		{"tag missing key", `{"all":[{"field":"tag","key":"region","value":"eu"}]}`, "k1", false},
		{"ingest key", `{"all":[{"field":"ingest_key_id","value":"k1"}]}`, "k1", true},
		{"ingest key miss", `{"all":[{"field":"ingest_key_id","value":"k2"}]}`, "k1", false},
		{"and both", `{"all":[{"field":"environment","value":"staging"},{"field":"tag","key":"service","value":"billing"}]}`, "k1", true},
		{"and miss", `{"all":[{"field":"environment","value":"staging"},{"field":"tag","key":"service","value":"web"}]}`, "k1", false},
		{"empty all", `{"all":[]}`, "k1", false},
		{"invalid json", `{`, "k1", false},
		{"unknown field", `{"all":[{"field":"release","value":"1.0"}]}`, "k1", false},
		{"unsupported op", `{"all":[{"field":"environment","op":"neq","value":"staging"}]}`, "k1", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := matchRule([]byte(tc.raw), tc.key, ev); got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}

func TestPickRoute(t *testing.T) {
	t.Parallel()
	ev := grouping.ParsedEvent{Environment: "staging", Tags: map[string]string{"service": "billing"}}
	def := "app"
	staging := routingRule{ID: "r1", ProjectID: "pay", Conditions: []byte(`{"all":[{"field":"environment","value":"staging"}]}`)}
	prod := routingRule{ID: "r2", ProjectID: "web", Conditions: []byte(`{"all":[{"field":"environment","value":"production"}]}`)}
	archived := routingRule{ID: "r3", ProjectID: "old", Conditions: []byte(`{"all":[{"field":"environment","value":"staging"}]}`), Archived: true}
	later := routingRule{ID: "r4", ProjectID: "ops", Conditions: []byte(`{"all":[{"field":"tag","key":"service","value":"billing"}]}`)}

	t.Run("first match wins", func(t *testing.T) {
		got := pickRoute([]routingRule{staging, later}, "k1", ev, &def)
		if got.ProjectID == nil || *got.ProjectID != "pay" || got.RuleID == nil || *got.RuleID != "r1" {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("skips archived destination", func(t *testing.T) {
		got := pickRoute([]routingRule{archived, later}, "k1", ev, &def)
		if got.ProjectID == nil || *got.ProjectID != "ops" || got.RuleID == nil || *got.RuleID != "r4" {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("falls back to default", func(t *testing.T) {
		got := pickRoute([]routingRule{prod}, "k1", ev, &def)
		if got.ProjectID == nil || *got.ProjectID != "app" || got.RuleID != nil {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("unassigned when no default", func(t *testing.T) {
		got := pickRoute([]routingRule{prod}, "k1", ev, nil)
		if got.ProjectID != nil || got.RuleID != nil {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("empty default is unassigned", func(t *testing.T) {
		empty := ""
		got := pickRoute(nil, "k1", ev, &empty)
		if got.ProjectID != nil {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("no rules uses default", func(t *testing.T) {
		got := pickRoute(nil, "k1", ev, &def)
		if got.ProjectID == nil || *got.ProjectID != "app" || got.RuleID != nil {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("broken rule does not steal later match", func(t *testing.T) {
		broken := routingRule{ID: "bad", ProjectID: "web", Conditions: []byte(`{`)}
		got := pickRoute([]routingRule{broken, later}, "k1", ev, &def)
		if got.ProjectID == nil || *got.ProjectID != "ops" || got.RuleID == nil || *got.RuleID != "r4" {
			t.Fatalf("%+v", got)
		}
	})
}
