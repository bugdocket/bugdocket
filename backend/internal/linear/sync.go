package linear

import "strings"

// Linear workflow types used for done-state mapping.
const (
	StateCompleted = "completed"
	StateCanceled  = "canceled"
	StateUnstarted = "unstarted"
	StateBacklog   = "backlog"
)

// LinearDone reports whether a Linear workflow type is a done state.
func LinearDone(stateType string) bool {
	switch strings.ToLower(strings.TrimSpace(stateType)) {
	case StateCompleted, StateCanceled:
		return true
	default:
		return false
	}
}

// BugdocketDone reports whether a Bugdocket status is a done state.
func BugdocketDone(status string) bool {
	return status == "resolved" || status == "archived"
}

// StateIDForStatus picks the Linear workflow state for a Bugdocket status.
// Muted leaves Linear unchanged (empty id). Resolved maps to completed,
// archived to canceled, and open maps to unstarted, else backlog.
func StateIDForStatus(status string, states []WorkflowState) string {
	switch status {
	case "resolved":
		return firstStateOfType(states, StateCompleted)
	case "archived":
		return firstStateOfType(states, StateCanceled)
	case "open":
		if id := firstStateOfType(states, StateUnstarted); id != "" {
			return id
		}
		return firstStateOfType(states, StateBacklog)
	default:
		return ""
	}
}

// OutboundStateID is the Linear state to write after a Bugdocket change.
// An open issue only reopens Linear when Linear is currently done, so an
// in-progress Linear ticket is left alone. Mute never changes Linear.
func OutboundStateID(status, linearType string, states []WorkflowState) string {
	switch status {
	case "resolved", "archived":
		want := StateIDForStatus(status, states)
		if want == "" {
			return ""
		}
		if status == "resolved" && strings.EqualFold(linearType, StateCompleted) {
			return ""
		}
		if status == "archived" && strings.EqualFold(linearType, StateCanceled) {
			return ""
		}
		return want
	case "open":
		if LinearDone(linearType) {
			return StateIDForStatus("open", states)
		}
		return ""
	default:
		return ""
	}
}

// UserByEmail finds a Linear user whose email matches, ignoring case.
func UserByEmail(users []User, email string) (User, bool) {
	want := strings.ToLower(strings.TrimSpace(email))
	if want == "" {
		return User{}, false
	}
	for _, u := range users {
		if strings.ToLower(strings.TrimSpace(u.Email)) == want {
			return u, true
		}
	}
	return User{}, false
}

func firstStateOfType(states []WorkflowState, typ string) string {
	for _, st := range states {
		if strings.EqualFold(st.Type, typ) && strings.TrimSpace(st.ID) != "" {
			return st.ID
		}
	}
	return ""
}
