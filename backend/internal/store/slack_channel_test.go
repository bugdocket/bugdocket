package store

import (
	"strings"
	"testing"
)

func TestValidateSlackChannel(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in      string
		wantErr string
	}{
		{"", ""},
		{"#alerts", ""},
		{"C01234567", ""},
		{"G01234567", ""},
		{"D01234567", ""},
		{"https://hooks.slack.com/services/T/B/X", "incoming webhook"},
		{"xoxb-abc", "organisation settings"},
		{"#", "empty"},
		{"alerts-payments", "channel id"},
	}
	for _, tc := range cases {
		err := validateSlackChannel(tc.in)
		if tc.wantErr == "" {
			if err != nil {
				t.Errorf("%q: unexpected error %v", tc.in, err)
			}
			continue
		}
		if err == nil {
			t.Errorf("%q: expected error", tc.in)
			continue
		}
		if msg := err.Error(); !strings.Contains(msg, tc.wantErr) {
			t.Errorf("%q: error %q, want substring %q", tc.in, msg, tc.wantErr)
		}
	}
}

func TestParseQuietEnvironments(t *testing.T) {
	t.Parallel()
	got := parseQuietEnvironments([]string{" staging, test ", "prod", "", "  "})
	if len(got) != 3 || got[0] != "staging" || got[1] != "test" || got[2] != "prod" {
		t.Fatalf("got %#v", got)
	}
	if len(parseQuietEnvironments(nil)) != 0 {
		t.Fatal("nil should be empty")
	}
}
