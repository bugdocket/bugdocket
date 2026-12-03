package grouping

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestEventSamplesCorpus checks every JSON event in a checkout of
// github.com/bugsink/event-samples. Set EVENT_SAMPLES to that directory.
func TestEventSamplesCorpus(t *testing.T) {
	dir := os.Getenv("EVENT_SAMPLES")
	if dir == "" {
		t.Skip("EVENT_SAMPLES not set")
	}
	var n int
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".json" {
			return nil
		}
		n++
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("%s: %v", path, err)
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		p, err := ParseSentryEvent(raw)
		if err != nil {
			t.Errorf("%s: parse: %v", rel, err)
			return nil
		}
		if p.ExceptionType == "" || p.Message == "" {
			t.Errorf("%s: empty type %q message %q", rel, p.ExceptionType, p.Message)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Errorf("%s: %v", rel, err)
			return nil
		}
		if _, ok := m["timestamp"]; ok && m["timestamp"] != nil {
			if _, ok := EventTime(m["timestamp"]); !ok {
				t.Errorf("%s: timestamp %#v", rel, m["timestamp"])
			}
		}
		disp, err := DisplayFromPayload(raw)
		if err != nil {
			t.Errorf("%s: display: %v", rel, err)
			return nil
		}
		if sampleHasFrames(m) && !hasDisplayFrames(disp.Exceptions) {
			t.Errorf("%s: stack dropped", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("no json events")
	}
}

func sampleHasFrames(m map[string]any) bool {
	if frameCount(m["stacktrace"]) > 0 {
		return true
	}
	for _, em := range exceptionRecords(m["exception"]) {
		if frameCount(em["stacktrace"]) > 0 {
			return true
		}
	}
	return threadStack(m["threads"]) != nil
}

func frameCount(v any) int {
	return len(framesOf(v))
}
