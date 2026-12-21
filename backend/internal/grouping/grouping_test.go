package grouping

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestNormaliseMessage(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, want string
	}{
		{"user 123 had 550e8400-e29b-41d4-a716-446655440000 at 2026-01-02T09:12:00Z", "user <num> had <uuid> at <date>"},
		{"plain", "plain"},
		{"id=99", "id=<num>"},
		{"could not connect to 192.0.2.10:5432 after 123ms", "could not connect to <ip>:<num> after <duration>"},
		{"peer 2001:db8:85a3::8a2e:370:7334 timed out", "peer <ip> timed out"},
		{"loopback ::1 refused", "loopback <ip> refused"},
		{"failed at 09:12:00", "failed at <num>:<num>:<num>"},
		{"std::string failed", "std::string failed"},
		{"foo::bar", "foo::bar"},
		{"user id 1234567 failed", "user id <num> failed"},
		{"user id 12345678 failed", "user id <num> failed"},
		{"timeout after 12345678 ms", "timeout after <num> ms"},
		{"mail user@example.com bounced", "mail <email> bounced"},
		{"GET https://api.example.com/v1/orders failed", "GET <url> failed"},
		{"missing /tmp/67eed793eee14712a1fdd90b8f0497bf", "missing /tmp/<hash>"},
		{"digest da39a3ee5e6b4b0d3255bfef95601890afd80709", "digest <hash>"},
		{"token deadbeefcafe", "token <hex>"},
		{"ratio 1.5 exceeded", "ratio <num> exceeded"},
		{"name='alice' active=true", "name=<str> active=true"},
		{`path="/tmp/a b"`, "path=<str>"},
		{"KeyError patient_phone", "KeyError patient_phone"},
	}
	for _, tc := range cases {
		if got := NormaliseMessage(tc.in); got != tc.want {
			t.Errorf("%q: got %q want %q", tc.in, got, tc.want)
		}
	}
}

func TestFingerprintSameAfterHashesAndDurations(t *testing.T) {
	t.Parallel()
	a := Fingerprint("FileNotFoundError", "ingest.py in load", "missing /tmp/67eed793eee14712a1fdd90b8f0497bf after 123ms")
	b := Fingerprint("FileNotFoundError", "ingest.py in load", "missing /tmp/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa after 9ms")
	if a != b {
		t.Fatal("expected same fingerprint after hash and duration placeholders")
	}
	c := Fingerprint("KeyError", "app.py in load", "patient_phone")
	d := Fingerprint("KeyError", "app.py in load", "patient_email")
	if c == d {
		t.Fatal("distinct messages must stay distinct")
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

func TestParseSentryEventSampleShapes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		raw     string
		typ     string
		message string
		culprit string
	}{
		{
			name:    "exception list",
			raw:     `{"exception":[{"type":"*errors.errorString","value":"job database","stacktrace":{"frames":[{"filename":"main.go","function":"main","in_app":true}]}}]}`,
			typ:     "*errors.errorString",
			message: "job database",
			culprit: "main.go in main",
		},
		{
			name:    "message object",
			raw:     `{"message":{"formatted":"videos timed out"}}`,
			typ:     "Error",
			message: "videos timed out",
		},
		{
			name:    "logentry string",
			raw:     `{"logentry":"plain log","exception":[{"type":"T","value":"v"}]}`,
			typ:     "T",
			message: "plain log",
		},
		{
			name:    "top-level stacktrace",
			raw:     `{"message":"task failed","stacktrace":{"frames":[{"filename":"typo3.php","function":"run","in_app":true}]}}`,
			typ:     "Error",
			message: "task failed",
			culprit: "typo3.php in run",
		},
		{
			name:    "thread stack",
			raw:     `{"message":"hello","threads":{"values":[{"current":true,"stacktrace":{"frames":[{"filename":"probe.py","function":"main","in_app":true}]}}]}}`,
			typ:     "Error",
			message: "hello",
			culprit: "probe.py in main",
		},
		{
			name:    "earlier exception keeps the fingerprint",
			raw:     `{"exception":{"values":[{"type":"AppError","value":"boom","stacktrace":{"frames":[{"filename":"app.py","function":"run","in_app":true}]}},{"type":"Wrapped","value":"wrap"}]},"threads":{"values":[{"crashed":true,"stacktrace":{"frames":[{"filename":"thread.py","function":"other","in_app":true}]}}]}}`,
			typ:     "Wrapped",
			message: "wrap",
		},
		{
			name:    "mechanism type",
			raw:     `{"exception":{"values":[{"mechanism":{"type":"NSError"},"stacktrace":{"frames":[{"filename":"app.m","function":"main","in_app":true}]}}]}}`,
			typ:     "NSError",
			message: "NSError",
			culprit: "app.m in main",
		},
		{
			name:    "null frames",
			raw:     `{"exception":{"values":[{"type":"E","value":"v","stacktrace":{"frames":null}}]}}`,
			typ:     "E",
			message: "v",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, err := ParseSentryEvent([]byte(tc.raw))
			if err != nil {
				t.Fatal(err)
			}
			if p.ExceptionType != tc.typ || p.Message != tc.message || p.Culprit != tc.culprit {
				t.Fatalf("type %q message %q culprit %q", p.ExceptionType, p.Message, p.Culprit)
			}
		})
	}
}

func TestParseSentryEventFingerprintInt(t *testing.T) {
	t.Parallel()
	raw := []byte(`{"fingerprint":["celery",123,"sentry.tasks.store.process_event"],"exception":{"values":[{"type":"E","value":"v"}]}}`)
	p, err := ParseSentryEvent(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.CustomFingerprint) != 3 || p.CustomFingerprint[1] != "123" {
		t.Fatalf("fingerprint %#v", p.CustomFingerprint)
	}
}

func TestParseStripsNullBytes(t *testing.T) {
	t.Parallel()
	raw := []byte(`{"exception":{"values":[{"type":"Exception","value":"class@anonymous\u0000dummy.php","stacktrace":{"frames":[{"filename":"dummy.php","function":"run\u0000name","in_app":true}]}}]}}`)
	p, err := ParseSentryEvent(raw)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(p.Message, "\x00") || strings.Contains(p.Culprit, "\x00") {
		t.Fatalf("message %q culprit %q", p.Message, p.Culprit)
	}
	if p.Message != "class@anonymous\\0dummy.php" {
		t.Fatalf("message %q", p.Message)
	}
	stored, err := json.Marshal(p.Raw)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(stored, []byte(`\u0000`)) || bytes.Contains(stored, []byte{0}) {
		t.Fatalf("payload %s", stored)
	}
}

func TestEventTime(t *testing.T) {
	t.Parallel()
	rfc, ok := EventTime("2024-12-12T16:19:37.131907238Z")
	if !ok || !rfc.Equal(time.Date(2024, 12, 12, 16, 19, 37, 131907238, time.UTC)) {
		t.Fatalf("rfc3339 %s ok=%v", rfc, ok)
	}
	unix, ok := EventTime(1726558445.5)
	want := time.Unix(1726558445, 5e8).UTC()
	if !ok || !unix.Equal(want) {
		t.Fatalf("unix %s want %s", unix, want)
	}
	fromStr, ok := EventTime("1726558445.5")
	if !ok || !fromStr.Equal(want) {
		t.Fatalf("numeric string %s", fromStr)
	}
	if _, ok := EventTime(1e12); ok {
		t.Fatal("1e12 is year 33658 and must not be stored")
	}
	if _, ok := EventTime(1e15); ok {
		t.Fatal("1e15 is outside the stored timestamp range")
	}
	if _, ok := EventTime(""); ok {
		t.Fatal("empty string should be missing")
	}
	if _, ok := EventTime(nil); ok {
		t.Fatal("nil should be missing")
	}
}

func TestDisplaySampleShapes(t *testing.T) {
	t.Parallel()
	list, err := DisplayFromPayload([]byte(`{"exception":[{"type":"*errors.errorString","value":"job database","stacktrace":{"frames":[{"filename":"main.go","function":"main","in_app":true}]}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Exceptions) != 1 || len(list.Exceptions[0].Frames) != 1 || list.Exceptions[0].Frames[0].Filename != "main.go" {
		t.Fatalf("exception list %#v", list.Exceptions)
	}
	thread, err := DisplayFromPayload([]byte(`{"message":"hello","threads":{"values":[{"current":true,"stacktrace":{"frames":[{"filename":"probe.py","function":"main","in_app":true}]}}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(thread.Exceptions) != 1 || thread.Exceptions[0].Frames[0].Filename != "probe.py" || thread.Exceptions[0].Value != "hello" {
		t.Fatalf("thread stack %#v", thread.Exceptions)
	}
	headers, err := DisplayFromPayload([]byte(`{"exception":{"values":[{"type":"E","value":"v"}]},"request":{"method":"GET","url":"http://example.test/","headers":{"Accept":["text/html","application/json"]}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if headers.Request == nil || headers.Request.Headers["Accept"] != "text/html, application/json" {
		t.Fatalf("headers %#v", headers.Request)
	}
	pairs, err := DisplayFromPayload([]byte(`{"exception":{"values":[{"type":"E","value":"v"}]},"request":{"method":"GET","url":"http://example.test/","headers":[["Accept",["text/html","application/json"]]]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if pairs.Request == nil || pairs.Request.Headers["Accept"] != "text/html, application/json" {
		t.Fatalf("header pairs %#v", pairs.Request)
	}
	crumbs, err := DisplayFromPayload([]byte(`{"message":"hi","breadcrumbs":{"values":[{"timestamp":1726558445.5,"message":"click"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	wantTS, ok := EventTime(1726558445.5)
	if !ok || len(crumbs.Breadcrumbs) != 1 || crumbs.Breadcrumbs[0].Timestamp != wantTS.Format(time.RFC3339Nano) {
		t.Fatalf("breadcrumb %#v", crumbs.Breadcrumbs)
	}
}
