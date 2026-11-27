// Package grouping fingerprints Sentry events and builds the issue display payload.
package grouping

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
)

var (
	uuidRe = regexp.MustCompile(`(?i)[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
	isoRe  = regexp.MustCompile(`\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:?\d{2})?`)
	numRe  = regexp.MustCompile(`\b\d+\b`)
)

// Frame is an internal stack-frame slice used only to pick culprit / in-app for fingerprinting. Not API JSON.
type Frame struct {
	Filename string
	AbsPath  string
	Function string
	InApp    *bool
}

// ParsedEvent is the ingest parse model: fields needed to fingerprint, route, and store an incoming Sentry event. Not returned as API JSON.
type ParsedEvent struct {
	EventID       string
	Timestamp     string
	Platform      string
	Level         string
	Environment   string
	Release       string
	ExceptionType string
	Message       string
	Culprit       string
	InAppFrame    string
	Handled       *bool
	Tags          map[string]string
	// CustomFingerprint is the SDK's fingerprint list, used by GroupingKey to override the default grouping.
	CustomFingerprint []string
	Raw               map[string]any
}

const defaultFingerprintPlaceholder = "{{ default }}"

// Algorithm describes how issue fingerprints are computed. Copied into GroupingInfo for API clients.
const Algorithm = "exception type + culprit + message; numbers, UUIDs, and dates in the message become placeholders before hashing"

func Fingerprint(exceptionType, culprit, message string) string {
	msg := NormaliseMessage(message)
	h := sha256.Sum256([]byte(exceptionType + "\x1f" + culprit + "\x1f" + msg))
	return hex.EncodeToString(h[:])
}

// GroupingKey returns the issue fingerprint for an event. An SDK fingerprint replaces the default
// grouping; "{{ default }}" stands for the default hash, so SDKs can extend it. When the field is
// absent or only expands to the default, the default hash is returned so existing issues keep their key.
func GroupingKey(p ParsedEvent) string {
	def := Fingerprint(p.ExceptionType, p.Culprit, p.Message)
	var parts []string
	for _, part := range p.CustomFingerprint {
		switch part {
		case "":
		case defaultFingerprintPlaceholder:
			parts = append(parts, def)
		default:
			parts = append(parts, part)
		}
	}
	if len(parts) == 0 || (len(parts) == 1 && parts[0] == def) {
		return def
	}
	h := sha256.Sum256([]byte(strings.Join(parts, "\x1f")))
	return hex.EncodeToString(h[:])
}

func NormaliseMessage(s string) string {
	s = uuidRe.ReplaceAllString(s, "<uuid>")
	s = isoRe.ReplaceAllString(s, "<date>")
	s = numRe.ReplaceAllString(s, "<num>")
	return strings.TrimSpace(s)
}

func ParseSentryEvent(raw []byte) (ParsedEvent, error) {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return ParsedEvent{}, fmt.Errorf("parse sentry event: %w", err)
	}
	p := ParsedEvent{Raw: m, Tags: map[string]string{}}
	p.EventID = str(m["event_id"])
	p.Timestamp = stringify(m["timestamp"])
	p.Platform = str(m["platform"])
	p.Level = str(m["level"])
	p.Environment = str(m["environment"])
	p.Release = str(m["release"])
	p.Tags = parseTags(m["tags"])
	p.CustomFingerprint = stringList(m["fingerprint"])

	if log, ok := m["logentry"].(map[string]any); ok {
		p.Message = str(log["formatted"])
		if p.Message == "" {
			p.Message = str(log["message"])
		}
	}
	if p.Message == "" {
		p.Message = str(m["message"])
	}

	frames := []Frame{}
	if ex, ok := m["exception"].(map[string]any); ok {
		if values, ok := ex["values"].([]any); ok && len(values) > 0 {
			last, _ := values[len(values)-1].(map[string]any)
			p.ExceptionType = str(last["type"])
			if p.Message == "" {
				p.Message = str(last["value"])
			} else if str(last["value"]) != "" && p.ExceptionType != "" {
				// keep log message; type still from exception
			}
			if p.Message == "" {
				p.Message = str(last["value"])
			}
			if mech, ok := last["mechanism"].(map[string]any); ok {
				if h, ok := mech["handled"].(bool); ok {
					p.Handled = &h
				}
			}
			if st, ok := last["stacktrace"].(map[string]any); ok {
				frames = parseFrames(st["frames"])
			}
		}
	}
	if p.ExceptionType == "" && p.Message != "" {
		p.ExceptionType = "Error"
	}
	p.Culprit, p.InAppFrame = culpritFrom(frames, str(m["culprit"]))
	if p.Message == "" {
		p.Message = p.ExceptionType
	}
	return p, nil
}

func parseFrames(v any) []Frame {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]Frame, 0, len(arr))
	for _, item := range arr {
		fm, ok := item.(map[string]any)
		if !ok {
			continue
		}
		f := Frame{
			Filename: str(fm["filename"]),
			AbsPath:  str(fm["abs_path"]),
			Function: str(fm["function"]),
		}
		if b, ok := fm["in_app"].(bool); ok {
			f.InApp = &b
		}
		out = append(out, f)
	}
	return out
}

func culpritFrom(frames []Frame, fallback string) (culprit, inApp string) {
	var firstApp *Frame
	for i := len(frames) - 1; i >= 0; i-- {
		f := frames[i]
		if f.InApp != nil && *f.InApp {
			firstApp = &f
			break
		}
	}
	if firstApp == nil && len(frames) > 0 {
		f := frames[len(frames)-1]
		firstApp = &f
	}
	if firstApp != nil {
		file := firstApp.Filename
		if file == "" {
			file = firstApp.AbsPath
		}
		inApp = file
		if firstApp.Function != "" {
			inApp = file + " in " + firstApp.Function
		}
		return inApp, inApp
	}
	return fallback, fallback
}

func parseTags(v any) map[string]string {
	out := map[string]string{}
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			out[k] = stringify(val)
		}
	case []any:
		for _, item := range t {
			switch pair := item.(type) {
			case []any:
				if len(pair) >= 2 {
					out[stringify(pair[0])] = stringify(pair[1])
				}
			case map[string]any:
				out[str(pair["key"])] = stringify(pair["value"])
			}
		}
	}
	return out
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func stringify(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case float64:
		if t == math.Trunc(t) {
			return fmt.Sprintf("%.0f", t)
		}
		return fmt.Sprintf("%v", t)
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return ""
		}
		s := string(b)
		if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
			return s[1 : len(s)-1]
		}
		return s
	}
}
