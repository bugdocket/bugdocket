package slack

import (
	"fmt"
	"strings"
)

// Message field keys for the ingest Slack card. Heading and public id always post.
const (
	FieldTitle       = "title"
	FieldTeam        = "team"
	FieldService     = "service"
	FieldEnvironment = "environment"
	FieldRelease     = "release"
	FieldFrame       = "frame"
	FieldAssignee    = "assignee"
	FieldCount       = "count"
	FieldLink        = "link"
)

var messageFieldOrder = []string{
	FieldTitle,
	FieldTeam,
	FieldService,
	FieldEnvironment,
	FieldRelease,
	FieldFrame,
	FieldAssignee,
	FieldCount,
	FieldLink,
}

// DefaultMessageFields is the organisation default: every configurable issue field.
func DefaultMessageFields() []string {
	out := make([]string, len(messageFieldOrder))
	copy(out, messageFieldOrder)
	return out
}

// NormalizeMessageFields drops blanks and duplicates, rejects unknown keys, and
// returns the remaining keys in the Slack card order.
func NormalizeMessageFields(in []string) ([]string, error) {
	seen := map[string]bool{}
	for _, raw := range in {
		key := strings.ToLower(strings.TrimSpace(raw))
		if key == "" {
			continue
		}
		if !knownMessageField(key) {
			return nil, fmt.Errorf("unknown Slack message field %q", raw)
		}
		seen[key] = true
	}
	out := []string{}
	for _, key := range messageFieldOrder {
		if seen[key] {
			out = append(out, key)
		}
	}
	return out, nil
}

// ResolveMessageFields uses the project override when it is set, otherwise the org list.
func ResolveMessageFields(org, project []string) []string {
	if project != nil {
		return project
	}
	if org == nil {
		return DefaultMessageFields()
	}
	return org
}

// HasMessageField reports whether the ingest card should include name.
// A nil list means the default (every field). An empty list includes none.
func HasMessageField(fields []string, name string) bool {
	if fields == nil {
		fields = DefaultMessageFields()
	}
	for _, f := range fields {
		if f == name {
			return true
		}
	}
	return false
}

func knownMessageField(key string) bool {
	for _, f := range messageFieldOrder {
		if f == key {
			return true
		}
	}
	return false
}
