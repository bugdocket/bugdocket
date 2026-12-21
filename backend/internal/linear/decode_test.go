package linear

import (
	"net/http"
	"testing"
)

func TestDecodeGraph(t *testing.T) {
	t.Parallel()
	var dest struct {
		OK bool `json:"ok"`
	}
	if err := decodeGraph(http.StatusUnauthorized, []byte(`{}`), &dest); err == nil || err.Error() != "Linear rejected the API key" {
		t.Fatalf("401: %v", err)
	}
	if err := decodeGraph(http.StatusOK, []byte(`not json`), &dest); err == nil {
		t.Fatal("invalid json")
	}
	if err := decodeGraph(http.StatusOK, []byte(`{"errors":[{"message":"Authentication required"}]}`), &dest); err == nil || err.Error() != "Linear rejected the API key" {
		t.Fatalf("auth error: %v", err)
	}
	if err := decodeGraph(http.StatusOK, []byte(`{"errors":[{"message":"team not found"}]}`), &dest); err == nil || err.Error() != "team not found" {
		t.Fatalf("graphql error: %v", err)
	}
	if err := decodeGraph(http.StatusBadGateway, []byte(`{"data":{"ok":true}}`), &dest); err == nil {
		t.Fatal("5xx")
	}
	if err := decodeGraph(http.StatusOK, []byte(`{"data":{"ok":true}}`), &dest); err != nil || !dest.OK {
		t.Fatalf("ok: %v %#v", err, dest)
	}
}
