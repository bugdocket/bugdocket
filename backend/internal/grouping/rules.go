package grouping

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	MaxRewriteRules         = 50
	MaxFingerprintRules     = 50
	MaxRuleNameLen          = 120
	MaxPatternLen           = 512
	MaxReplacementLen       = 512
	MaxGroupingMessageLen   = 8192
	MaxFingerprintParts     = 16
	MaxFingerprintPartLen   = 256
	MaxFingerprintTitleLen  = 180
	MaxFingerprintCondCount = 16
)

const (
	SourceSDK     = "sdk"
	SourceRule    = "rule"
	SourceDefault = "default"
)

// RewriteRule is one org-level regex rewrite applied to the grouping message.
type RewriteRule struct {
	ID          string
	Name        string
	Pattern     string
	Replacement string
	Enabled     bool
}

// FingerprintCondition is one AND matcher on a fingerprint rule.
type FingerprintCondition struct {
	Field string `json:"field"`
	Key   string `json:"key,omitempty"`
	Value string `json:"value"`
}

// FingerprintRule assigns a fingerprint when every condition matches.
type FingerprintRule struct {
	ID          string
	Name        string
	Enabled     bool
	Conditions  []FingerprintCondition
	Fingerprint []string
	Title       string
}

// Rules is the org's grouping configuration, already ordered by position.
type Rules struct {
	Rewrite     []RewriteRule
	Fingerprint []FingerprintRule
}

// Decision is the grouping outcome for one event.
type Decision struct {
	Fingerprint       string
	Source            string
	RuleID            string
	RuleName          string
	SDKFingerprint    []string
	NormalisedMessage string
	RewriteMessage    string
	Title             string
}

var fingerprintVarRe = regexp.MustCompile(`\{\{\s*([^{}]+?)\s*\}\}`)

// Decide returns the issue fingerprint and grouping explanation for an event.
// SDK fingerprint wins, then the first matching fingerprint rule, then the
// default key after built-in normalisation and rewrite rules.
func Decide(p ParsedEvent, rules Rules) Decision {
	msg := capGroupingMessage(p.Message)
	normalised := NormaliseMessage(msg)
	rewritten := ApplyRewrite(normalised, rules.Rewrite)
	def := hashGrouping(p.ExceptionType, p.Culprit, rewritten)
	out := Decision{
		Fingerprint:       def,
		Source:            SourceDefault,
		SDKFingerprint:    append([]string(nil), p.CustomFingerprint...),
		NormalisedMessage: normalised,
		RewriteMessage:    rewritten,
	}

	if key, ok := sdkGroupingKey(p.CustomFingerprint, def); ok {
		out.Fingerprint = key
		out.Source = SourceSDK
		return out
	}

	for _, rule := range rules.Fingerprint {
		if !rule.Enabled || !matchFingerprintRule(rule, p) {
			continue
		}
		out.Fingerprint = expandFingerprint(rule.Fingerprint, def, p)
		out.Source = SourceRule
		out.RuleID = rule.ID
		out.RuleName = rule.Name
		out.Title = strings.TrimSpace(rule.Title)
		return out
	}
	return out
}

func sdkGroupingKey(parts []string, def string) (string, bool) {
	var expanded []string
	for _, part := range parts {
		switch part {
		case "":
		case defaultFingerprintPlaceholder:
			expanded = append(expanded, def)
		default:
			expanded = append(expanded, part)
		}
	}
	if len(expanded) == 0 || (len(expanded) == 1 && expanded[0] == def) {
		return def, false
	}
	return hashParts(expanded), true
}

// ApplyRewrite runs enabled rewrite rules in order on an already-normalised message.
func ApplyRewrite(normalised string, rules []RewriteRule) string {
	s := capGroupingMessage(normalised)
	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}
		re, err := regexp.Compile(rule.Pattern)
		if err != nil {
			continue
		}
		s = re.ReplaceAllString(s, rule.Replacement)
		s = capGroupingMessage(s)
	}
	return strings.TrimSpace(s)
}

func matchFingerprintRule(rule FingerprintRule, p ParsedEvent) bool {
	if len(rule.Conditions) == 0 {
		return false
	}
	for _, c := range rule.Conditions {
		if !matchFingerprintCondition(c, p) {
			return false
		}
	}
	return true
}

func matchFingerprintCondition(c FingerprintCondition, p ParsedEvent) bool {
	switch c.Field {
	case "exception_type":
		return globMatch(c.Value, p.ExceptionType)
	case "message":
		return globMatch(c.Value, p.Message)
	case "culprit":
		return globMatch(c.Value, p.Culprit)
	case "tag":
		return globMatch(c.Value, p.Tags[c.Key])
	default:
		return false
	}
}

func expandFingerprint(parts []string, def string, p ParsedEvent) string {
	expanded := make([]string, 0, len(parts))
	for _, part := range parts {
		expanded = append(expanded, expandFingerprintPart(part, def, p))
	}
	if len(expanded) == 0 || (len(expanded) == 1 && expanded[0] == def) {
		return def
	}
	return hashParts(expanded)
}

func expandFingerprintPart(part, def string, p ParsedEvent) string {
	return fingerprintVarRe.ReplaceAllStringFunc(part, func(m string) string {
		inner := strings.TrimSpace(fingerprintVarRe.FindStringSubmatch(m)[1])
		switch inner {
		case "default":
			return def
		case "type":
			return p.ExceptionType
		case "culprit":
			return p.Culprit
		case "transaction":
			return p.Transaction
		}
		if key, ok := strings.CutPrefix(inner, "tags."); ok {
			return p.Tags[key]
		}
		return m
	})
}

func globMatch(pattern, value string) bool {
	var b strings.Builder
	b.WriteByte('^')
	for _, r := range pattern {
		switch r {
		case '*':
			b.WriteString(".*")
		case '?':
			b.WriteByte('.')
		default:
			b.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	b.WriteByte('$')
	re, err := regexp.Compile(b.String())
	if err != nil {
		return false
	}
	return re.MatchString(value)
}

func hashGrouping(exceptionType, culprit, message string) string {
	return hashParts([]string{exceptionType, culprit, message})
}

func hashParts(parts []string) string {
	return FingerprintHash(strings.Join(parts, "\x1f"))
}

// CapGroupingMessage truncates a message to the grouping length limit.
func CapGroupingMessage(s string) string {
	return capGroupingMessage(s)
}

func capGroupingMessage(s string) string {
	if utf8.RuneCountInString(s) <= MaxGroupingMessageLen {
		return s
	}
	n := 0
	for i := range s {
		if n == MaxGroupingMessageLen {
			return s[:i]
		}
		n++
	}
	return s
}

// ValidateRewriteRule checks a rewrite rule before it is stored.
func ValidateRewriteRule(name, pattern, replacement string) error {
	if err := validateRuleName(name); err != nil {
		return err
	}
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		return fmt.Errorf("pattern required")
	}
	if utf8.RuneCountInString(pattern) > MaxPatternLen {
		return fmt.Errorf("pattern is too long")
	}
	if _, err := regexp.Compile(pattern); err != nil {
		return fmt.Errorf("invalid regex")
	}
	if utf8.RuneCountInString(replacement) > MaxReplacementLen {
		return fmt.Errorf("replacement is too long")
	}
	return nil
}

// ValidateFingerprintRule checks a fingerprint rule before it is stored.
func ValidateFingerprintRule(name string, conditions []FingerprintCondition, parts []string, title string) error {
	if err := validateRuleName(name); err != nil {
		return err
	}
	if err := validateFingerprintConditions(conditions); err != nil {
		return err
	}
	if err := validateFingerprintParts(parts); err != nil {
		return err
	}
	if utf8.RuneCountInString(title) > MaxFingerprintTitleLen {
		return fmt.Errorf("title is too long")
	}
	return nil
}

func validateRuleName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("name required")
	}
	if utf8.RuneCountInString(name) > MaxRuleNameLen {
		return fmt.Errorf("name is too long")
	}
	return nil
}

func validateFingerprintConditions(conditions []FingerprintCondition) error {
	if len(conditions) == 0 {
		return fmt.Errorf("add at least one condition")
	}
	if len(conditions) > MaxFingerprintCondCount {
		return fmt.Errorf("too many conditions")
	}
	for _, c := range conditions {
		if strings.TrimSpace(c.Value) == "" {
			return fmt.Errorf("condition value required")
		}
		switch c.Field {
		case "exception_type", "message", "culprit":
		case "tag":
			if strings.TrimSpace(c.Key) == "" {
				return fmt.Errorf("tag key required")
			}
		default:
			return fmt.Errorf("unknown condition field")
		}
	}
	return nil
}

func validateFingerprintParts(parts []string) error {
	if len(parts) == 0 {
		return fmt.Errorf("fingerprint parts required")
	}
	if len(parts) > MaxFingerprintParts {
		return fmt.Errorf("too many fingerprint parts")
	}
	for _, part := range parts {
		if strings.TrimSpace(part) == "" {
			return fmt.Errorf("fingerprint parts required")
		}
		if utf8.RuneCountInString(part) > MaxFingerprintPartLen {
			return fmt.Errorf("fingerprint part is too long")
		}
		if err := validateFingerprintVars(part); err != nil {
			return err
		}
	}
	return nil
}

func validateFingerprintVars(part string) error {
	for _, m := range fingerprintVarRe.FindAllStringSubmatch(part, -1) {
		inner := strings.TrimSpace(m[1])
		switch inner {
		case "default", "type", "culprit", "transaction":
			continue
		}
		if key, ok := strings.CutPrefix(inner, "tags."); ok && key != "" {
			continue
		}
		return fmt.Errorf("unknown variable")
	}
	return nil
}
