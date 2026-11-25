package grouping

import "testing"

func TestNormaliseMessage(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, want string
	}{
		{"user 123 had 550e8400-e29b-41d4-a716-446655440000 at 2026-01-02T09:12:00Z", "user <num> had <uuid> at <date>"},
		{"plain", "plain"},
		{"id=99", "id=<num>"},
	}
	for _, tc := range cases {
		if got := NormaliseMessage(tc.in); got != tc.want {
			t.Errorf("%q: got %q want %q", tc.in, got, tc.want)
		}
	}
}

func TestFingerprintSameAfterNumbers(t *testing.T) {
	a := Fingerprint("ValueError", "app.py in foo", "user 1 failed")
	b := Fingerprint("ValueError", "app.py in foo", "user 99 failed")
	if a != b {
		t.Fatal("expected same fingerprint")
	}
}

func TestGroupingKeyHonoursSDKFingerprint(t *testing.T) {
	t.Parallel()
	base := ParsedEvent{ExceptionType: "ValueError", Culprit: "app.py in foo", Message: "user 1 failed"}
	def := Fingerprint(base.ExceptionType, base.Culprit, base.Message)
	cases := []struct {
		name    string
		custom  []string
		wantDef bool
	}{
		{"no field", nil, true},
		{"empty part", []string{""}, true},
		{"default placeholder only", []string{"{{ default }}"}, true},
		{"custom only", []string{"checkout"}, false},
		{"default plus custom", []string{"{{ default }}", "billing"}, false},
	}
	for _, tc := range cases {
		ev := base
		ev.CustomFingerprint = tc.custom
		got := GroupingKey(ev)
		if (got == def) != tc.wantDef {
			t.Errorf("%s: got %q, default %q", tc.name, got, def)
		}
	}
}

func TestGroupingKeyCustomFingerprintIgnoresMessage(t *testing.T) {
	t.Parallel()
	a := ParsedEvent{ExceptionType: "ValueError", Message: "user 1 failed", CustomFingerprint: []string{"checkout"}}
	b := ParsedEvent{ExceptionType: "TimeoutError", Message: "gateway timed out", CustomFingerprint: []string{"checkout"}}
	if GroupingKey(a) != GroupingKey(b) {
		t.Fatal("expected same key for the same custom fingerprint")
	}
}

func TestParseSentryEventReadsFingerprint(t *testing.T) {
	t.Parallel()
	raw := []byte(`{"fingerprint": ["{{ default }}", "billing"], "exception": {"values": [{"type": "ValueError", "value": "x"}]}}`)
	p, err := ParseSentryEvent(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.CustomFingerprint) != 2 || p.CustomFingerprint[0] != "{{ default }}" || p.CustomFingerprint[1] != "billing" {
		t.Fatalf("custom fingerprint %#v", p.CustomFingerprint)
	}
}

func TestDisplayFromPayload(t *testing.T) {
	raw := []byte(`{
		"event_id": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"platform": "python",
		"environment": "production",
		"release": "1.2.0",
		"level": "error",
		"user": {"email": "dev@localhost"},
		"request": {"method": "GET", "url": "https://example.org/checkout?x=1"},
		"contexts": {"browser": {"name": "Chrome", "version": "120"}, "os": {"name": "macOS"}},
		"exception": {"values": [{"type": "ValueError", "value": "user 42 failed", "stacktrace": {"frames": [
			{"filename": "app.py", "function": "charge", "lineno": 10, "in_app": true}
		]}}]}
	}`)
	d, err := DisplayFromPayload(raw)
	if err != nil {
		t.Fatal(err)
	}
	if d.Tags["user"] != "dev@localhost" {
		t.Fatalf("user tag %q", d.Tags["user"])
	}
	if d.Tags["url"] != "https://example.org/checkout" {
		t.Fatalf("url tag %q", d.Tags["url"])
	}
	if d.Tags["browser"] != "Chrome 120" {
		t.Fatalf("browser tag %q", d.Tags["browser"])
	}
	if len(d.Exceptions) != 1 || d.Exceptions[0].Type != "ValueError" {
		t.Fatalf("exceptions %#v", d.Exceptions)
	}
	if len(d.Exceptions[0].Frames) != 1 || d.Exceptions[0].Frames[0].Lineno == nil || *d.Exceptions[0].Frames[0].Lineno != 10 {
		t.Fatalf("frames %#v", d.Exceptions[0].Frames)
	}
}
