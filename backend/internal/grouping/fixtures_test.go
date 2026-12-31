package grouping

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGroupingFixtures(t *testing.T) {
	wantRaw, err := os.ReadFile("testdata/grouping-keys.json")
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]string
	if err := json.Unmarshal(wantRaw, &want); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir("testdata")
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") || e.Name() == "grouping-keys.json" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join("testdata", e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := ParseSentryEvent(raw)
		if err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		got := GroupingKey(parsed)
		exp, ok := want[e.Name()]
		if !ok {
			t.Errorf("%s: missing expected fingerprint %s", e.Name(), got)
			continue
		}
		if got != exp {
			t.Errorf("%s: fingerprint %s, want %s", e.Name(), got, exp)
		}
		seen++
	}
	if seen == 0 {
		t.Fatal("no fixtures")
	}
	if seen != len(want) {
		t.Fatalf("checked %d fixtures, expected %d", seen, len(want))
	}
}
