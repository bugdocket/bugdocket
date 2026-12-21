// Package grouping fingerprints Sentry events and builds the issue display payload.
package grouping

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	uuidRe     = regexp.MustCompile(`(?i)[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
	isoRe      = regexp.MustCompile(`\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:?\d{2})?`)
	emailRe    = regexp.MustCompile(`(?i)\b[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}\b`)
	urlRe      = regexp.MustCompile(`(?i)\bhttps?://[^\s]+`)
	ipv6Re     = regexp.MustCompile(`(?i)(?:[0-9a-f]{0,4}:){2,7}[0-9a-f]{0,4}`)
	ipv4Re     = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
	sha256Re   = regexp.MustCompile(`(?i)\b[0-9a-f]{64}\b`)
	sha1Re     = regexp.MustCompile(`(?i)\b[0-9a-f]{40}\b`)
	md5Re      = regexp.MustCompile(`(?i)\b[0-9a-f]{32}\b`)
	hexRe      = regexp.MustCompile(`(?i)\b[0-9a-f]{8,}\b`)
	quotedRe   = regexp.MustCompile(`\b([A-Za-z_][\w]*)=(?:'[^']*'|"[^"]*")`)
	durationRe = regexp.MustCompile(`\b\d+(?:\.\d+)?(?:ns|us|µs|ms|s|m|h)\b`)
	floatRe    = regexp.MustCompile(`\b\d+\.\d+\b`)
	numRe      = regexp.MustCompile(`\b\d+\b`)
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
	Transaction   string
	InAppFrame    string
	Handled       *bool
	Tags          map[string]string
	// CustomFingerprint is the SDK's fingerprint list, used by GroupingKey to override the default grouping.
	CustomFingerprint []string
	Raw               map[string]any
}

const defaultFingerprintPlaceholder = "{{ default }}"

// Algorithm describes how issue fingerprints are computed. Copied into GroupingInfo for API clients.
const Algorithm = "SDK fingerprint, then the first matching fingerprint rule, then exception type + culprit + rewritten message"

// Fingerprint is the default issue key: SHA-256 of exception type, culprit, and
// the normalised message. Incidental values are replaced first so retries of the
// same bug stay one issue.
func Fingerprint(exceptionType, culprit, message string) string {
	msg := NormaliseMessage(capGroupingMessage(message))
	return hashGrouping(exceptionType, culprit, msg)
}

// FingerprintHash is the hex SHA-256 of s. Used for default keys and joined fingerprint parts.
func FingerprintHash(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// GroupingKey returns the issue fingerprint for an event with no org rules.
// An SDK fingerprint replaces the default grouping; "{{ default }}" stands for
// the default hash, so SDKs can extend it. When the field is absent or only
// expands to the default, the default hash is returned so existing issues keep their key.
func GroupingKey(p ParsedEvent) string {
	return Decide(p, Rules{}).Fingerprint
}

// NormaliseMessage replaces incidental values so two reports of the same bug
// hash to one issue. Order matters: UUIDs and dates must go before bare numbers,
// and hashes before shorter hex tokens.
func NormaliseMessage(s string) string {
	s = uuidRe.ReplaceAllString(s, "<uuid>")
	s = isoRe.ReplaceAllString(s, "<date>")
	s = emailRe.ReplaceAllString(s, "<email>")
	s = urlRe.ReplaceAllString(s, "<url>")
	s = replaceIPv6(s)
	s = ipv4Re.ReplaceAllString(s, "<ip>")
	s = sha256Re.ReplaceAllString(s, "<hash>")
	s = sha1Re.ReplaceAllString(s, "<hash>")
	s = md5Re.ReplaceAllString(s, "<hash>")
	s = hexRe.ReplaceAllStringFunc(s, replaceHexToken)
	s = quotedRe.ReplaceAllString(s, "${1}=<str>")
	s = durationRe.ReplaceAllString(s, "<duration>")
	s = floatRe.ReplaceAllString(s, "<num>")
	s = numRe.ReplaceAllString(s, "<num>")
	return strings.TrimSpace(s)
}

func replaceHexToken(m string) string {
	for i := 0; i < len(m); i++ {
		c := m[i]
		if c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' {
			return "<hex>"
		}
	}
	return m
}

func replaceIPv6(s string) string {
	idxs := ipv6Re.FindAllStringIndex(s, -1)
	if len(idxs) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	replaced := false
	for _, loc := range idxs {
		start, end := loc[0], loc[1]
		if start < last || !ipv6Boundary(s, start, end) {
			continue
		}
		ip := net.ParseIP(s[start:end])
		if ip == nil || ip.To4() != nil {
			continue
		}
		b.WriteString(s[last:start])
		b.WriteString("<ip>")
		last = end
		replaced = true
	}
	if !replaced {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

func ipv6Boundary(s string, start, end int) bool {
	if start > 0 && isIPv6TokenChar(s[start-1]) {
		return false
	}
	if end < len(s) && isIPv6TokenChar(s[end]) {
		return false
	}
	return true
}

func isIPv6TokenChar(c byte) bool {
	return c == ':' || c == '.' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// ParseSentryEvent reads the fields needed to fingerprint, route, and store an event.
func ParseSentryEvent(raw []byte) (ParsedEvent, error) {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return ParsedEvent{}, fmt.Errorf("parse sentry event: %w", err)
	}
	// Postgres text and jsonb reject U+0000. PHP anonymous class names use it as a
	// separator, so keep a visible "\0" instead of gluing the two parts together.
	stripNUL(m)
	p := parsedBasics(m)
	records := exceptionRecords(m["exception"])
	frames := applyException(&p, records)
	// A message event can carry its stack at the top level or on a thread.
	// Use that only when the exception chain has no frames, so a thread stack
	// does not replace an earlier exception's frames in the fingerprint.
	if len(frames) == 0 && !exceptionChainHasFrames(records) {
		frames = framesOf(fallbackStack(m))
	}
	if p.ExceptionType == "" && (p.Message != "" || len(frames) > 0) {
		p.ExceptionType = "Error"
	}
	p.Culprit, p.InAppFrame = culpritFrom(frames, str(m["culprit"]))
	if p.Message == "" {
		p.Message = p.ExceptionType
	}
	return p, nil
}

func parsedBasics(m map[string]any) ParsedEvent {
	p := ParsedEvent{Raw: m, Tags: map[string]string{}}
	p.EventID = str(m["event_id"])
	p.Timestamp = stringify(m["timestamp"])
	p.Platform = str(m["platform"])
	p.Level = str(m["level"])
	p.Environment = str(m["environment"])
	p.Release = str(m["release"])
	p.Transaction = str(m["transaction"])
	p.Tags = parseTags(m["tags"])
	p.CustomFingerprint = stringList(m["fingerprint"])
	// logentry wins over message. Both may be a string or a {formatted, message} object.
	p.Message = textOf(m["logentry"])
	if p.Message == "" {
		p.Message = textOf(m["message"])
	}
	return p
}

func applyException(p *ParsedEvent, records []map[string]any) []Frame {
	if len(records) == 0 {
		return nil
	}
	last := records[len(records)-1]
	p.ExceptionType = str(last["type"])
	if p.ExceptionType == "" {
		p.ExceptionType = mechanismType(last)
	}
	if p.Message == "" {
		p.Message = str(last["value"])
	}
	if mech, ok := last["mechanism"].(map[string]any); ok {
		if h, ok := mech["handled"].(bool); ok {
			p.Handled = &h
		}
	}
	return framesOf(last["stacktrace"])
}

func stripNUL(v any) {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			if s, ok := val.(string); ok {
				if strings.Contains(s, "\x00") {
					t[k] = strings.ReplaceAll(s, "\x00", `\0`)
				}
				continue
			}
			stripNUL(val)
		}
	case []any:
		for i, val := range t {
			if s, ok := val.(string); ok {
				if strings.Contains(s, "\x00") {
					t[i] = strings.ReplaceAll(s, "\x00", `\0`)
				}
				continue
			}
			stripNUL(val)
		}
	}
}

// textOf reads a Sentry message or logentry, which is either a string or an object.
func textOf(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case map[string]any:
		if s := str(t["formatted"]); s != "" {
			return s
		}
		return str(t["message"])
	default:
		return ""
	}
}

// exceptionRecords accepts the standard {"values": [...]} object and the bare
// array some SDKs send (the Go sample is one of those).
func exceptionRecords(v any) []map[string]any {
	var items []any
	switch t := v.(type) {
	case map[string]any:
		if values, ok := t["values"].([]any); ok {
			items = values
		} else if t["type"] != nil || t["value"] != nil || t["stacktrace"] != nil {
			items = []any{t}
		}
	case []any:
		items = t
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if em, ok := item.(map[string]any); ok {
			out = append(out, em)
		}
	}
	return out
}

func exceptionChainHasFrames(records []map[string]any) bool {
	for _, em := range records {
		if len(framesOf(em["stacktrace"])) > 0 {
			return true
		}
	}
	return false
}

func mechanismType(em map[string]any) string {
	mech, ok := em["mechanism"].(map[string]any)
	if !ok {
		return ""
	}
	return str(mech["type"])
}

func framesOf(v any) []Frame {
	switch t := v.(type) {
	case map[string]any:
		return parseFrames(t["frames"])
	case []any:
		return parseFrames(t)
	default:
		return nil
	}
}

// fallbackStack is the stack to use when the exception itself has no frames.
func fallbackStack(m map[string]any) any {
	if st := stackWithFrames(m["stacktrace"]); st != nil {
		return st
	}
	return threadStack(m["threads"])
}

func stackWithFrames(v any) any {
	if len(framesOf(v)) == 0 {
		return nil
	}
	return v
}

func threadStack(v any) any {
	var crashed, current, first any
	for _, item := range threadItems(v) {
		tm, ok := item.(map[string]any)
		if !ok {
			continue
		}
		st := stackWithFrames(tm["stacktrace"])
		if st == nil {
			continue
		}
		if crashed == nil && truthy(tm["crashed"]) {
			crashed = st
		}
		if current == nil && truthy(tm["current"]) {
			current = st
		}
		if first == nil {
			first = st
		}
	}
	if crashed != nil {
		return crashed
	}
	if current != nil {
		return current
	}
	return first
}

func threadItems(v any) []any {
	switch t := v.(type) {
	case map[string]any:
		items, _ := t["values"].([]any)
		return items
	case []any:
		return t
	default:
		return nil
	}
}

func truthy(v any) bool {
	b, ok := v.(bool)
	return ok && b
}

// EventTime reads a Sentry timestamp: RFC3339 or unix seconds (a number or a numeric string).
func EventTime(v any) (time.Time, bool) {
	switch t := v.(type) {
	case string:
		return eventTimeString(strings.TrimSpace(t))
	case float64:
		return unixSeconds(t)
	case json.Number:
		f, err := t.Float64()
		if err != nil {
			return time.Time{}, false
		}
		return unixSeconds(f)
	default:
		return time.Time{}, false
	}
}

func eventTimeText(v any) string {
	if t, ok := EventTime(v); ok {
		return t.Format(time.RFC3339Nano)
	}
	return stringify(v)
}

func eventTimeString(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return storableEventTime(t.UTC())
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return unixSeconds(f)
	}
	return time.Time{}, false
}

func unixSeconds(f float64) (time.Time, bool) {
	if math.IsNaN(f) || math.IsInf(f, 0) || f <= 0 {
		return time.Time{}, false
	}
	sec, frac := math.Modf(f)
	ns := int64(math.Round(frac * 1e9))
	if ns >= 1e9 {
		sec++
		ns -= 1e9
	}
	return storableEventTime(time.Unix(int64(sec), ns).UTC())
}

// storableEventTime keeps timestamps Postgres timestamptz can store without
// sorting an issue centuries into the future. 1e12 seconds is year 33658 and
// would pin last_seen; 1e15 is past the type's upper bound and the insert fails.
func storableEventTime(t time.Time) (time.Time, bool) {
	if t.Year() < 1970 || t.Year() > 9999 {
		return time.Time{}, false
	}
	return t, true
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
			out[k] = fieldString(val)
		}
	case []any:
		for _, item := range t {
			switch pair := item.(type) {
			case []any:
				if len(pair) >= 2 {
					out[stringify(pair[0])] = fieldString(pair[1])
				}
			case map[string]any:
				out[str(pair["key"])] = fieldString(pair["value"])
			}
		}
	}
	return out
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

// fieldString renders a tag or header value. SDKs sometimes send a list of strings.
func fieldString(v any) string {
	arr, ok := v.([]any)
	if !ok {
		return stringify(v)
	}
	parts := make([]string, 0, len(arr))
	for _, item := range arr {
		if s := stringify(item); s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, ", ")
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
