package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bugdocket/internal/store"

	"github.com/gin-gonic/gin"
)

func TestEnvelopeHeaderEventID(t *testing.T) {
	t.Parallel()
	if got := envelopeHeaderEventID([]byte(`{"event_id":"fc6d8c0c43fc4630ad850ee518f1b9d0"}` + "\n")); got != "fc6d8c0c43fc4630ad850ee518f1b9d0" {
		t.Fatalf("plain: %q", got)
	}
	if got := envelopeHeaderEventID([]byte(`{"event_id":"FC6D8C0C-43FC-4630-AD85-0EE518F1B9D0"}` + "\n")); got != "fc6d8c0c43fc4630ad850ee518f1b9d0" {
		t.Fatalf("hyphenated: %q", got)
	}
	if got := envelopeHeaderEventID([]byte(`{}` + "\n")); got != "" {
		t.Fatalf("missing: %q", got)
	}
}

func TestEnvelopeEmptyReturnsID(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	srv := &Server{Frontend: "http://localhost:5173"}
	body := `{"event_id":"fc6d8c0c43fc4630ad850ee518f1b9d0"}` + "\n"
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/1/envelope/", strings.NewReader(body))
	srv.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status %d %s", w.Code, w.Body.String())
	}
}

func TestParseEnvelope(t *testing.T) {
	t.Parallel()
	event := `{"event_id":"aa","message":"boom"}`
	body := "{}\n" + fmt.Sprintf(`{"type":"event","length":%d}`, len(event)) + "\n" + event + "\n"
	got, err := parseEnvelope([]byte(body))
	if err != nil || len(got) != 1 || string(got[0]) != event {
		t.Fatalf("got %#v %v", got, err)
	}
	empty, err := parseEnvelope(nil)
	if err != nil || empty != nil {
		t.Fatalf("empty %#v %v", empty, err)
	}
	short := "{}\n" + `{"type":"event","length":20}` + "\n" + `{"message":"x"}`
	if _, err := parseEnvelope([]byte(short)); err == nil {
		t.Fatal("truncated item accepted")
	}
}

func TestSentryAuth(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest(http.MethodPost, "/api/1/store/?sentry_key=pub", nil)
	r.Header.Set("X-Sentry-Auth", `Sentry sentry_key="hdr", sentry_secret="sec"`)
	pub, sec := sentryAuth(r)
	if pub != "hdr" || sec != "sec" {
		t.Fatalf("got %q %q", pub, sec)
	}
}

func TestWriteErr(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	cases := []struct {
		err  error
		code int
	}{
		{store.ErrUnauthorized, http.StatusUnauthorized},
		{store.ErrIngestReach, http.StatusForbidden},
		{store.ErrForbidden, http.StatusForbidden},
		{store.ErrNotFound, http.StatusNotFound},
		{store.ErrConflict, http.StatusConflict},
		{store.ErrBadRequest, http.StatusBadRequest},
		{store.ErrTooMany, http.StatusTooManyRequests},
	}
	for _, tc := range cases {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/x", nil)
		writeErr(c, tc.err)
		if w.Code != tc.code {
			t.Errorf("%v: got %d want %d", tc.err, w.Code, tc.code)
		}
		if !strings.Contains(w.Body.String(), "error") {
			t.Errorf("%v: body %s", tc.err, w.Body.String())
		}
		if errors.Is(tc.err, store.ErrIngestReach) && !strings.Contains(w.Body.String(), store.ErrIngestReach.Error()) {
			t.Errorf("reach body %s", w.Body.String())
		}
		if errors.Is(tc.err, store.ErrForbidden) && strings.Contains(w.Body.String(), store.ErrIngestReach.Error()) {
			t.Errorf("forbidden reused reach text: %s", w.Body.String())
		}
	}
}

func TestHealth(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	srv := &Server{Frontend: "http://localhost:5173"}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	srv.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"ok"`) {
		t.Fatalf("body %s", w.Body.String())
	}
}

func TestIngestHandlerIsIngestOnly(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	srv := &Server{Frontend: "http://localhost:5173"}
	h := srv.IngestHandler()

	health := httptest.NewRecorder()
	h.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if health.Code != http.StatusOK {
		t.Fatalf("health %d", health.Code)
	}

	body := `{"event_id":"fc6d8c0c43fc4630ad850ee518f1b9d0"}` + "\n"
	envelope := httptest.NewRecorder()
	h.ServeHTTP(envelope, httptest.NewRequest(http.MethodPost, "/api/1/envelope/", strings.NewReader(body)))
	if envelope.Code != http.StatusUnauthorized {
		t.Fatalf("envelope %d %s", envelope.Code, envelope.Body.String())
	}

	session := httptest.NewRecorder()
	h.ServeHTTP(session, httptest.NewRequest(http.MethodGet, "/api/me", nil))
	if session.Code != http.StatusNotFound {
		t.Fatalf("session %d", session.Code)
	}
	login := httptest.NewRecorder()
	loginReq := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"email":"a@b.c","password":"password12"}`))
	loginReq.Header.Set("Origin", "http://localhost:5173")
	h.ServeHTTP(login, loginReq)
	if login.Code != http.StatusNotFound {
		t.Fatalf("login %d", login.Code)
	}
}
