package httpapi

import (
	"net/http"
	"testing"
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
