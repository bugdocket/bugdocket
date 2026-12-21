package store

import (
	"encoding/json"

	"bugdocket/internal/grouping"
)

// routingRule is one enabled rule loaded for an ingest decision. Internal helper.
type routingRule struct {
	ID         string
	ProjectID  string
	Conditions []byte
	Archived   bool
}

// routePick is the destination chosen for one event. Internal helper.
type routePick struct {
	ProjectID *string
	RuleID    *string
}

// routingCondition is one AND matcher on a routing rule. Internal helper.
type routingCondition struct {
	Field string `json:"field"`
	Key   string `json:"key"`
	Op    string `json:"op"`
	Value string `json:"value"`
}

// pickRoute applies first-match routing. Archived destinations are skipped so a
// rule cannot send new events to a retired project. No match uses defaultProject;
// a nil default leaves the issue unassigned.
func pickRoute(rules []routingRule, ingestKeyID string, ev grouping.ParsedEvent, defaultProject *string) routePick {
	for _, r := range rules {
		if r.Archived {
			continue
		}
		if matchRule(r.Conditions, ingestKeyID, ev) {
			id := r.ID
			pid := r.ProjectID
			return routePick{ProjectID: &pid, RuleID: &id}
		}
	}
	if defaultProject == nil || *defaultProject == "" {
		return routePick{}
	}
	def := *defaultProject
	return routePick{ProjectID: &def}
}

// matchRule reports whether every AND condition matches. Empty or invalid JSON
// never matches, so a broken rule cannot steal events from later rules.
func matchRule(raw []byte, ingestKeyID string, ev grouping.ParsedEvent) bool {
	var spec struct {
		All []routingCondition `json:"all"`
	}
	if json.Unmarshal(raw, &spec) != nil || len(spec.All) == 0 {
		return false
	}
	for _, c := range spec.All {
		if !matchCondition(c, ingestKeyID, ev) {
			return false
		}
	}
	return true
}

// matchCondition applies one routing predicate. Only eq is supported; environment
// compares case-insensitively because SDKs send Production and production.
func matchCondition(c routingCondition, ingestKeyID string, ev grouping.ParsedEvent) bool {
	if c.Op != "" && c.Op != "eq" {
		return false
	}
	switch c.Field {
	case "environment":
		return eqFold(ev.Environment, c.Value)
	case "tag":
		return ev.Tags[c.Key] == c.Value
	case "ingest_key_id":
		return ingestKeyID == c.Value
	default:
		return false
	}
}
