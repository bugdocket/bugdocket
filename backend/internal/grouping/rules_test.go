package grouping

import (
	"strings"
	"testing"
)

func TestApplyRewriteOrderAndDisabled(t *testing.T) {
	t.Parallel()
	rules := []RewriteRule{
		{Pattern: `booking <hex>`, Replacement: "booking <id>", Enabled: true},
		{Pattern: `booking <id>`, Replacement: "booking", Enabled: false},
		{Pattern: `user <num>`, Replacement: "user", Enabled: true},
	}
	got := ApplyRewrite(NormaliseMessage("booking deadbeef and user 9"), rules)
	if got != "booking <id> and user" {
		t.Fatalf("got %q", got)
	}
}

func TestApplyRewriteNoMatchKeepsBuiltIn(t *testing.T) {
	t.Parallel()
	got := ApplyRewrite(NormaliseMessage("user 12 failed"), []RewriteRule{
		{Pattern: `timeout`, Replacement: "down", Enabled: true},
	})
	if got != "user <num> failed" {
		t.Fatalf("got %q", got)
	}
}

func TestApplyRewriteEmptyReplacement(t *testing.T) {
	t.Parallel()
	got := ApplyRewrite("keep drop", []RewriteRule{
		{Pattern: ` drop`, Replacement: "", Enabled: true},
	})
	if got != "keep" {
		t.Fatalf("got %q", got)
	}
}

func TestApplyRewriteAfterBuiltInPlaceholders(t *testing.T) {
	t.Parallel()
	normalised := NormaliseMessage("missing /tmp/67eed793eee14712a1fdd90b8f0497bf")
	if normalised != "missing /tmp/<hash>" {
		t.Fatalf("normalised %q", normalised)
	}
	got := ApplyRewrite(normalised, []RewriteRule{
		{Pattern: `/tmp/<hash>`, Replacement: "/tmp/<file>", Enabled: true},
	})
	if got != "missing /tmp/<file>" {
		t.Fatalf("got %q", got)
	}
}

func TestFingerprintRuleMatchers(t *testing.T) {
	t.Parallel()
	base := ParsedEvent{
		ExceptionType: "OperationalError",
		Message:       "could not connect to db-1",
		Culprit:       "db.py in connect",
		Transaction:   "checkout",
		Tags:          map[string]string{"service": "billing"},
	}
	cases := []struct {
		name string
		cond FingerprintCondition
		ok   bool
	}{
		{"type glob", FingerprintCondition{Field: "exception_type", Value: "Operational*"}, true},
		{"type miss", FingerprintCondition{Field: "exception_type", Value: "ValueError"}, false},
		{"message glob", FingerprintCondition{Field: "message", Value: "could not connect*"}, true},
		{"culprit glob", FingerprintCondition{Field: "culprit", Value: "db.py in *"}, true},
		{"tag", FingerprintCondition{Field: "tag", Key: "service", Value: "bill*"}, true},
		{"tag miss", FingerprintCondition{Field: "tag", Key: "service", Value: "web"}, false},
	}
	for _, tc := range cases {
		rule := FingerprintRule{Enabled: true, Conditions: []FingerprintCondition{tc.cond}, Fingerprint: []string{"db-down"}}
		got := Decide(base, Rules{Fingerprint: []FingerprintRule{rule}})
		matched := got.Source == SourceRule
		if matched != tc.ok {
			t.Errorf("%s: matched %v", tc.name, matched)
		}
	}
}

func TestFingerprintRuleANDAndFirstMatch(t *testing.T) {
	t.Parallel()
	ev := ParsedEvent{ExceptionType: "OperationalError", Message: "db down", Culprit: "db.py in connect"}
	rules := Rules{Fingerprint: []FingerprintRule{
		{ID: "1", Name: "disabled", Enabled: false, Conditions: []FingerprintCondition{{Field: "exception_type", Value: "OperationalError"}}, Fingerprint: []string{"skip"}},
		{ID: "2", Name: "and-miss", Enabled: true, Conditions: []FingerprintCondition{
			{Field: "exception_type", Value: "OperationalError"},
			{Field: "culprit", Value: "other.py*"},
		}, Fingerprint: []string{"miss"}},
		{ID: "3", Name: "first", Enabled: true, Conditions: []FingerprintCondition{{Field: "exception_type", Value: "OperationalError"}}, Fingerprint: []string{"db-down"}},
		{ID: "4", Name: "second", Enabled: true, Conditions: []FingerprintCondition{{Field: "exception_type", Value: "*"}}, Fingerprint: []string{"later"}},
	}}
	got := Decide(ev, rules)
	if got.Source != SourceRule || got.RuleName != "first" {
		t.Fatalf("got %+v", got)
	}
	if got.Fingerprint != hashParts([]string{"db-down"}) {
		t.Fatalf("fingerprint %s", got.Fingerprint)
	}
}

func TestFingerprintRuleVariables(t *testing.T) {
	t.Parallel()
	ev := ParsedEvent{
		ExceptionType: "OperationalError",
		Message:       "db down",
		Culprit:       "db.py in connect",
		Transaction:   "checkout",
		Tags:          map[string]string{"region": "eu"},
	}
	def := Decide(ev, Rules{}).Fingerprint
	rule := FingerprintRule{
		Enabled:    true,
		Conditions: []FingerprintCondition{{Field: "exception_type", Value: "*"}},
		Fingerprint: []string{
			"{{ default }}", "{{ type }}", "{{ culprit }}", "{{ transaction }}", "{{ tags.region }}",
		},
	}
	got := Decide(ev, Rules{Fingerprint: []FingerprintRule{rule}})
	want := hashParts([]string{def, "OperationalError", "db.py in connect", "checkout", "eu"})
	if got.Fingerprint != want {
		t.Fatalf("got %s want %s", got.Fingerprint, want)
	}
}

func TestDecidePrecedence(t *testing.T) {
	t.Parallel()
	ev := ParsedEvent{
		ExceptionType:     "OperationalError",
		Message:           "booking deadbeef",
		Culprit:           "app.py in charge",
		CustomFingerprint: []string{"sdk-group"},
	}
	rules := Rules{
		Rewrite: []RewriteRule{{Pattern: `booking <hex>`, Replacement: "booking", Enabled: true}},
		Fingerprint: []FingerprintRule{{
			Name: "db", Enabled: true,
			Conditions:  []FingerprintCondition{{Field: "exception_type", Value: "OperationalError"}},
			Fingerprint: []string{"db-down"},
		}},
	}
	sdk := Decide(ev, rules)
	if sdk.Source != SourceSDK || sdk.Fingerprint != hashParts([]string{"sdk-group"}) {
		t.Fatalf("sdk %+v", sdk)
	}

	ev.CustomFingerprint = nil
	rule := Decide(ev, rules)
	if rule.Source != SourceRule || rule.Fingerprint != hashParts([]string{"db-down"}) {
		t.Fatalf("rule %+v", rule)
	}

	rules.Fingerprint = nil
	rewritten := Decide(ev, rules)
	plain := Decide(ParsedEvent{ExceptionType: ev.ExceptionType, Culprit: ev.Culprit, Message: "booking cafebabe"}, rules)
	if rewritten.Source != SourceDefault || rewritten.Fingerprint != plain.Fingerprint {
		t.Fatalf("rewrite grouping %+v vs %+v", rewritten, plain)
	}
	if rewritten.RewriteMessage != "booking" {
		t.Fatalf("rewrite %q", rewritten.RewriteMessage)
	}

	none := Decide(ev, Rules{})
	if none.Source != SourceDefault || none.Fingerprint != Fingerprint(ev.ExceptionType, ev.Culprit, ev.Message) {
		t.Fatalf("default %+v", none)
	}
}

func TestValidateRewriteAndFingerprint(t *testing.T) {
	t.Parallel()
	if err := ValidateRewriteRule("hashes", `(`, ""); err == nil || err.Error() != "invalid regex" {
		t.Fatalf("invalid regex: %v", err)
	}
	if err := ValidateRewriteRule("hashes", strings.Repeat("a", MaxPatternLen+1), ""); err == nil {
		t.Fatal("expected over-long pattern")
	}
	if err := ValidateFingerprintRule("db", []FingerprintCondition{{Field: "exception_type", Value: "*"}}, nil, ""); err == nil {
		t.Fatal("expected empty fingerprint parts")
	}
	if err := ValidateFingerprintRule("db", []FingerprintCondition{{Field: "exception_type", Value: "*"}}, []string{"{{ nope }}"}, ""); err == nil {
		t.Fatal("expected unknown variable")
	}
	if err := ValidateFingerprintRule("db", []FingerprintCondition{{Field: "exception_type", Value: "*"}}, []string{"{{ default }}", "{{ tags.region }}"}, "Database down"); err != nil {
		t.Fatal(err)
	}
}

func TestGlobMatch(t *testing.T) {
	t.Parallel()
	if !globMatch("Oper?tional*", "OperationalError") {
		t.Fatal("expected glob match")
	}
	if globMatch("ValueError", "OperationalError") {
		t.Fatal("expected glob miss")
	}
}
