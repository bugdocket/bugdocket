package httpapi

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"bugdocket/internal/store"
)

var pngDot = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d,
	0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89, 0x00, 0x00, 0x00,
	0x0a, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00, 0x00, 0x00, 0x00, 0x49,
	0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
}

func TestUpdateAvatarErrors(t *testing.T) {
	h, _, _ := groupingAPIServer(t)
	cookie := loginCookie(t, h, store.AdminEmail, "password12")

	code, body := putAvatar(t, h, cookie, "", nil)
	if code != http.StatusBadRequest || errorMessage(t, body) != "choose a picture" {
		t.Fatalf("missing file: %d %s", code, body)
	}

	tooBig := bytes.Repeat([]byte("a"), maxAvatar+1)
	code, body = putAvatar(t, h, cookie, "big.png", tooBig)
	if code != http.StatusBadRequest || errorMessage(t, body) != "picture is too large (2 MB max)" {
		t.Fatalf("over 2 MB: %d %s", code, body)
	}

	overReader := bytes.Repeat([]byte("a"), maxAvatar+64<<10+1)
	code, body = putAvatar(t, h, cookie, "huge.png", overReader)
	if code != http.StatusBadRequest || errorMessage(t, body) != "picture is too large (2 MB max)" {
		t.Fatalf("over request limit: %d %s", code, body)
	}

	code, body = putAvatar(t, h, cookie, "note.txt", []byte("not a picture"))
	if code != http.StatusBadRequest || errorMessage(t, body) != "use a jpeg, png, gif, or webp" {
		t.Fatalf("wrong type: %d %s", code, body)
	}

	code, body = putAvatar(t, h, cookie, "a.png", pngDot)
	if code != http.StatusOK {
		t.Fatalf("png: %d %s", code, body)
	}
	var user store.User
	if err := json.Unmarshal([]byte(body), &user); err != nil {
		t.Fatal(err)
	}
	if !user.HasAvatar {
		t.Fatalf("png stored: %+v", user)
	}
}

func putAvatar(t *testing.T, h http.Handler, cookie, filename string, data []byte) (int, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	if filename != "" {
		part, err := w.CreateFormFile("file", filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPut, "/api/me/avatar", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Origin", "https://bugs.example.com")
	req.AddCookie(&http.Cookie{Name: "bugdocket_session", Value: cookie})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func errorMessage(t *testing.T, body string) string {
	t.Helper()
	var out struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("json %s: %v", body, err)
	}
	return out.Error
}
