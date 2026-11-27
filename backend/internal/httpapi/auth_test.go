package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestBearerToken(t *testing.T) {
	t.Parallel()
	cases := []struct {
		header string
		want   string
	}{
		{"", ""},
		{"Basic abc", ""},
		{"Bearer", ""},
		{"Bearer tok", "tok"},
		{"bearer tok", "tok"},
		{"Bearer  tok  ", "tok"},
		{"Bearer bdkt_abc", "bdkt_abc"},
	}
	for _, tc := range cases {
		r, _ := http.NewRequest(http.MethodGet, "/", nil)
		if tc.header != "" {
			r.Header.Set("Authorization", tc.header)
		}
		if got := bearerToken(r); got != tc.want {
			t.Errorf("Authorization %q: got %q, want %q", tc.header, got, tc.want)
		}
	}
}

func TestSetupRequiresSession(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	h := (&Server{}).Handler()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/setup", strings.NewReader(`{"password":"x","org_name":"Acme","team_name":"Eng","project_name":"App"}`))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("setup without session: %d %s", w.Code, w.Body.String())
	}
}

func TestSetupAllowed(t *testing.T) {
	t.Parallel()
	cases := []struct {
		method, path string
		want         bool
	}{
		{http.MethodGet, "/api/health", true},
		{http.MethodGet, "/api/bootstrap", true},
		{http.MethodPost, "/api/login", true},
		{http.MethodPost, "/api/logout", true},
		{http.MethodPost, "/api/setup", true},
		{http.MethodGet, "/api/me", true},
		{http.MethodPatch, "/api/me", false},
		{http.MethodGet, "/api/issues", false},
		{http.MethodPost, "/api/1/store/", false},
		{http.MethodGet, "/login", true},
	}
	for _, tc := range cases {
		if got := setupAllowed(tc.method, tc.path); got != tc.want {
			t.Errorf("%s %s: got %v, want %v", tc.method, tc.path, got, tc.want)
		}
	}
}
