package slack

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestIssueCardFormatsTitleAndEscapes(t *testing.T) {
	t.Parallel()
	payload := issueCardPayload(NotifyJob{
		Channel:  "#alerts",
		Kind:     KindNew,
		PublicID: "APP-1",
		Title:    "TypeError: checkout <failed> & cart is empty",
		Team:     "Engineering",
		Frame:    "checkout.py in place_order",
		Count:    1,
		Link:     "http://localhost:5176/issues/APP-1",
	})
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, want := range []string{
		"`TypeError`",
		`checkout \u0026lt;failed\u0026gt; \u0026amp; cart is empty`,
		"`checkout.py in place_order`",
		`"type":"button"`,
		"http://localhost:5176/issues/APP-1",
		colorNew,
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("card missing %q: %s", want, s)
		}
	}
	if strings.Contains(s, "checkout <failed>") {
		t.Fatalf("unescaped title: %s", s)
	}
}

func TestIssueCardKeepsPlainTitle(t *testing.T) {
	t.Parallel()
	if got := formatIssueTitle("boom"); got != "boom" {
		t.Fatalf("plain title %q", got)
	}
	if got := formatIssueTitle("error connecting to job database"); got != "error connecting to job database" {
		t.Fatalf("message title %q", got)
	}
}

func cardJSON(t *testing.T, body map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(body["attachments"])
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) == "null" {
		t.Fatalf("missing attachments: %#v", body)
	}
	return string(raw)
}
