package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestOnboardingAfterSetup(t *testing.T) {
	h, _, _ := groupingAPIServer(t)
	cookie := loginCookie(t, h, "admin@bugdocket", "password12")

	code, body := groupingJSON(t, h, http.MethodGet, "/api/bootstrap", cookie, nil)
	if code != http.StatusOK {
		t.Fatalf("bootstrap: %d %s", code, body)
	}
	var boot struct {
		NeedsSetup      bool   `json:"needs_setup"`
		NeedsOnboarding bool   `json:"needs_onboarding"`
		OnboardingStep  string `json:"onboarding_step"`
	}
	if err := json.Unmarshal([]byte(body), &boot); err != nil {
		t.Fatal(err)
	}
	if boot.NeedsSetup || !boot.NeedsOnboarding || boot.OnboardingStep != "dsn" {
		t.Fatalf("bootstrap after setup: %+v", boot)
	}

	code, body = groupingJSON(t, h, http.MethodPatch, "/api/onboarding", cookie, map[string]any{"step": "teams"})
	if code != http.StatusOK {
		t.Fatalf("patch step: %d %s", code, body)
	}

	code, body = groupingJSON(t, h, http.MethodPost, "/api/onboarding/complete", cookie, nil)
	if code != http.StatusOK {
		t.Fatalf("complete: %d %s", code, body)
	}

	code, body = groupingJSON(t, h, http.MethodGet, "/api/bootstrap", cookie, nil)
	if code != http.StatusOK {
		t.Fatalf("bootstrap done: %d %s", code, body)
	}
	if err := json.Unmarshal([]byte(body), &boot); err != nil {
		t.Fatal(err)
	}
	if boot.NeedsOnboarding || boot.OnboardingStep != "done" {
		t.Fatalf("bootstrap after finish: %+v", boot)
	}
}
