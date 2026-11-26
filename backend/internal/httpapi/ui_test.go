package httpapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestServeUI(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("spa"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "app.js"), []byte("js"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := (&Server{UIDir: dir}).Handler()

	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		h.ServeHTTP(w, req)
		return w
	}

	if w := get("/assets/app.js"); w.Code != http.StatusOK || w.Body.String() != "js" {
		t.Fatalf("asset: %d %q", w.Code, w.Body.String())
	}
	if w := get("/issues/abc"); w.Code != http.StatusOK || w.Body.String() != "spa" {
		t.Fatalf("spa: %d %q", w.Code, w.Body.String())
	}
	if w := get("/api/nope"); w.Code != http.StatusNotFound || w.Body.String() == "spa" {
		t.Fatalf("api 404: %d %q", w.Code, w.Body.String())
	}
	if w := get("/api/health"); w.Code != http.StatusOK {
		t.Fatalf("health: %d", w.Code)
	}
}
