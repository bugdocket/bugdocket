package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestLogPathRedactsInviteToken(t *testing.T) {
	t.Parallel()
	if got := logPath("/api/invites/super-secret-token"); got != "/api/invites/…" {
		t.Fatalf("got %q", got)
	}
	if got := logPath("/api/invites"); got != "/api/invites" {
		t.Fatalf("list path: %q", got)
	}
	if got := logPath("/api/login"); got != "/api/login" {
		t.Fatalf("other path: %q", got)
	}
}

func TestSecurityHeaders(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	want := map[string]string{
		"X-Content-Type-Options":  "nosniff",
		"X-Frame-Options":         "DENY",
		"Referrer-Policy":         "strict-origin-when-cross-origin",
		"Content-Security-Policy": "frame-ancestors 'none'",
	}
	local := httptest.NewRecorder()
	(&Server{PublicURL: "http://127.0.0.1:8080"}).Handler().ServeHTTP(
		local, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	for k, v := range want {
		if got := local.Header().Get(k); got != v {
			t.Errorf("local %s: %q want %q", k, got, v)
		}
	}
	if got := local.Header().Get("Strict-Transport-Security"); got != "" {
		t.Errorf("local HSTS: %q", got)
	}

	prod := httptest.NewRecorder()
	(&Server{PublicURL: "https://bugs.example.com"}).Handler().ServeHTTP(
		prod, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	for k, v := range want {
		if got := prod.Header().Get(k); got != v {
			t.Errorf("prod %s: %q want %q", k, got, v)
		}
	}
	if got := prod.Header().Get("Strict-Transport-Security"); got != "max-age=31536000; includeSubDomains" {
		t.Errorf("prod HSTS: %q", got)
	}
}

func TestCookieSecureFromPublicURL(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	cases := []struct {
		public string
		secure bool
	}{
		{"http://127.0.0.1:8080", false},
		{"https://bugs.example.com", true},
		{"HTTPS://bugs.example.com", true},
	}
	for _, tc := range cases {
		s := &Server{PublicURL: tc.public}
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/api/login", nil)
		s.setSession(c, "tok")
		got := strings.ToLower(w.Header().Get("Set-Cookie"))
		hasSecure := strings.Contains(got, "secure")
		if hasSecure != tc.secure {
			t.Errorf("%s: cookie %q secure=%v want %v", tc.public, got, hasSecure, tc.secure)
		}
		if !strings.Contains(got, "httponly") {
			t.Errorf("%s: missing httponly: %q", tc.public, got)
		}
	}
}

func TestAllowedOriginsLocalVsHTTPS(t *testing.T) {
	t.Parallel()
	local := (&Server{
		PublicURL: "http://127.0.0.1:8080",
		Frontend:  "http://localhost:5173",
	}).allowedOrigins()
	for _, o := range []string{"http://127.0.0.1:8080", "http://localhost:5173", "http://127.0.0.1:5173"} {
		if _, ok := local[o]; !ok {
			t.Errorf("local missing %s", o)
		}
	}

	prod := (&Server{
		PublicURL: "https://bugs.example.com",
		Frontend:  "http://localhost:5173",
	}).allowedOrigins()
	if _, ok := prod["https://bugs.example.com"]; !ok {
		t.Fatal("prod missing public origin")
	}
	if _, ok := prod["http://localhost:5173"]; ok {
		t.Fatal("prod should not allow default local frontend")
	}

	split := (&Server{
		PublicURL: "https://api.example.com",
		Frontend:  "https://app.example.com",
	}).allowedOrigins()
	if _, ok := split["https://app.example.com"]; !ok {
		t.Fatal("split UI origin missing")
	}
}

func TestCSRFCookieOrigin(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	s := &Server{PublicURL: "https://bugs.example.com", Frontend: "https://bugs.example.com"}
	h := s.Handler()

	hit := func(origin, auth string, cookie bool) int {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPatch, "/api/me", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		if cookie {
			req.AddCookie(&http.Cookie{Name: "bugdocket_session", Value: "sess"})
		}
		h.ServeHTTP(w, req)
		return w.Code
	}

	if code := hit("https://evil.example", "", true); code != http.StatusForbidden {
		t.Fatalf("evil origin: %d", code)
	}
	if code := hit("https://bugs.example.com", "", true); code == http.StatusForbidden {
		t.Fatal("allowed origin blocked by CSRF")
	}
	if code := hit("", "", false); code != http.StatusUnauthorized {
		t.Fatalf("no cookie: %d", code)
	}

	login := func(origin string) (int, string) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"email":"a@b.c","password":"password12"}`))
		req.Header.Set("Content-Type", "application/json")
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		h.ServeHTTP(w, req)
		return w.Code, w.Body.String()
	}
	if code, body := login("https://evil.example"); code != http.StatusForbidden || !strings.Contains(body, "This request did not come from the bugdocket site") {
		t.Fatalf("login evil origin: %d %s", code, body)
	}
	if code, body := login(""); code != http.StatusForbidden || !strings.Contains(body, "Open the app and try again.") {
		t.Fatalf("login missing origin: %d %s", code, body)
	}

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/1/envelope/", strings.NewReader("{}"))
	req.AddCookie(&http.Cookie{Name: "bugdocket_session", Value: "sess"})
	req.Header.Set("Origin", "https://evil.example")
	h.ServeHTTP(w, req)
	if w.Code == http.StatusForbidden {
		t.Fatalf("ingest blocked by CSRF: %d %s", w.Code, w.Body.String())
	}
}

func TestParseTrustedProxies(t *testing.T) {
	t.Parallel()
	if got := parseTrustedProxies(""); len(got) != 3 {
		t.Fatalf("default: %v", got)
	}
	if parseTrustedProxies("none") != nil {
		t.Fatal("none should disable")
	}
	got := parseTrustedProxies("10.0.0.0/8")
	if len(got) != 1 || got[0] != "10.0.0.0/8" {
		t.Fatalf("custom: %v", got)
	}
}
