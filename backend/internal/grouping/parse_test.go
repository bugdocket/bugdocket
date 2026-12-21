package grouping

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestParseSentryEventRejectsInvalidJSON(t *testing.T) {
	t.Parallel()
	if _, err := ParseSentryEvent([]byte(`{`)); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestParseTagsShapes(t *testing.T) {
	t.Parallel()
	obj, err := ParseSentryEvent([]byte(`{"message":"x","tags":{"service":"billing","n":2}}`))
	if err != nil {
		t.Fatal(err)
	}
	if obj.Tags["service"] != "billing" || obj.Tags["n"] != "2" {
		t.Fatalf("object tags %#v", obj.Tags)
	}
	pairs, err := ParseSentryEvent([]byte(`{"message":"x","tags":[["service","billing"],["region","eu"]]}`))
	if err != nil {
		t.Fatal(err)
	}
	if pairs.Tags["service"] != "billing" || pairs.Tags["region"] != "eu" {
		t.Fatalf("pair tags %#v", pairs.Tags)
	}
	keyed, err := ParseSentryEvent([]byte(`{"message":"x","tags":[{"key":"service","value":["bill","ing"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if keyed.Tags["service"] != "bill, ing" {
		t.Fatalf("keyed tags %#v", keyed.Tags)
	}
}

func TestStringifyAndFieldString(t *testing.T) {
	t.Parallel()
	if stringify(nil) != "" || stringify("a") != "a" || stringify(2.0) != "2" || stringify(1.5) != "1.5" {
		t.Fatalf("stringify basics")
	}
	if stringify(true) != "true" {
		t.Fatalf("bool %q", stringify(true))
	}
	if fieldString([]any{"a", "", "b"}) != "a, b" {
		t.Fatalf("list %q", fieldString([]any{"a", "", "b"}))
	}
}

func TestCulpritFallsBackToAbsPath(t *testing.T) {
	t.Parallel()
	p, err := ParseSentryEvent([]byte(`{"exception":{"values":[{"type":"E","value":"v","stacktrace":{"frames":[{"abs_path":"/src/app.py","function":"run","in_app":true}]}}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if p.Culprit != "/src/app.py in run" {
		t.Fatalf("culprit %q", p.Culprit)
	}
}

func TestThreadStackPrefersCrashed(t *testing.T) {
	t.Parallel()
	p, err := ParseSentryEvent([]byte(`{"message":"boom","threads":{"values":[
		{"current":true,"stacktrace":{"frames":[{"filename":"current.py","function":"main","in_app":true}]}},
		{"crashed":true,"stacktrace":{"frames":[{"filename":"crash.py","function":"die","in_app":true}]}}
	]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if p.Culprit != "crash.py in die" {
		t.Fatalf("culprit %q", p.Culprit)
	}
}

func TestEventTimeRejectsNonFinite(t *testing.T) {
	t.Parallel()
	if _, ok := EventTime(math.NaN()); ok {
		t.Fatal("NaN")
	}
	if _, ok := EventTime(math.Inf(1)); ok {
		t.Fatal("Inf")
	}
	if _, ok := EventTime(-1.0); ok {
		t.Fatal("negative")
	}
	n := json.Number("1726558445.5")
	got, ok := EventTime(n)
	want, _ := EventTime(1726558445.5)
	if !ok || !got.Equal(want) {
		t.Fatalf("json.Number %s ok=%v", got, ok)
	}
	if _, ok := EventTime(json.Number("nope")); ok {
		t.Fatal("bad json.Number")
	}
	if _, ok := EventTime("not-a-time"); ok {
		t.Fatal("garbage string")
	}
}

func TestFingerprintDiffersByTypeAndCulprit(t *testing.T) {
	t.Parallel()
	a := Fingerprint("ValueError", "app.py in foo", "boom")
	b := Fingerprint("KeyError", "app.py in foo", "boom")
	c := Fingerprint("ValueError", "app.py in bar", "boom")
	if a == b || a == c {
		t.Fatal("type and culprit must change the fingerprint")
	}
}

func TestNormaliseKeepsWordsThatLookLikeHexWithoutLetters(t *testing.T) {
	t.Parallel()
	if got := NormaliseMessage("user id 12345678 failed"); got != "user id <num> failed" {
		t.Fatalf("%q", got)
	}
}

func TestCapGroupingMessage(t *testing.T) {
	t.Parallel()
	if CapGroupingMessage("short") != "short" {
		t.Fatal("short")
	}
	long := strings.Repeat("a", MaxGroupingMessageLen+8)
	got := CapGroupingMessage(long)
	if utf8.RuneCountInString(got) != MaxGroupingMessageLen {
		t.Fatalf("len %d", utf8.RuneCountInString(got))
	}
	multi := strings.Repeat("é", MaxGroupingMessageLen+2)
	got = CapGroupingMessage(multi)
	if utf8.RuneCountInString(got) != MaxGroupingMessageLen {
		t.Fatalf("runes %d", utf8.RuneCountInString(got))
	}
}
