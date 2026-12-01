package main

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
)

func TestValidateIngestConfig(t *testing.T) {
	t.Parallel()
	if err := validateIngestConfig("127.0.0.1:8080", "", ""); err != nil {
		t.Fatal(err)
	}
	if err := validateIngestConfig("127.0.0.1:8080", "", "https://ingest.internal"); err != nil {
		t.Fatal(err)
	}
	if err := validateIngestConfig("127.0.0.1:8080", "", "https://ingest.internal/"); err != nil {
		t.Fatal(err)
	}
	if err := validateIngestConfig("127.0.0.1:8080", "127.0.0.1:8081", ""); err == nil {
		t.Fatal("listen without url")
	}
	if err := validateIngestConfig("127.0.0.1:8080", "127.0.0.1:8080", "https://ingest.internal"); err == nil {
		t.Fatal("same address")
	}
	if err := validateIngestConfig("0.0.0.0:8080", ":8080", "https://ingest.internal"); err == nil {
		t.Fatal("wildcard addresses share a socket")
	}
	if err := validateIngestConfig(":8080", "[::]:8080", "https://ingest.internal"); err == nil {
		t.Fatal("unspecified ipv6 shares a socket with an empty host")
	}
	if err := validateIngestConfig("127.0.0.1:8080", "127.0.0.1:8081", "https://ingest.internal"); err != nil {
		t.Fatal(err)
	}
	if err := validateIngestConfig("127.0.0.1:8080", "", "ingest.internal"); err == nil {
		t.Fatal("relative url")
	}
	if err := validateIngestConfig("127.0.0.1:8080", "", "https://key:secret@ingest.internal/3"); err == nil {
		t.Fatal("dsn pasted as ingest url")
	}
	if err := validateIngestConfig("127.0.0.1:8080", "", "https://ingest.internal/api"); err == nil {
		t.Fatal("path")
	}
	if err := validateIngestConfig("127.0.0.1:8080", "", "https://ingest.internal?x=1"); err == nil {
		t.Fatal("query")
	}
}

func TestServeReleasesEarlierListenerWhenBindFails(t *testing.T) {
	held, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	freeAddr := free.Addr().String()
	free.Close()

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	err = serve(log,
		namedListener{name: "api", srv: &http.Server{Addr: freeAddr, Handler: http.NewServeMux()}},
		namedListener{name: "ingest", srv: &http.Server{Addr: held.Addr().String(), Handler: http.NewServeMux()}},
	)
	if err == nil {
		t.Fatal("expected bind error")
	}
	again, err := net.Listen("tcp", freeAddr)
	if err != nil {
		t.Fatalf("first listener still bound: %v", err)
	}
	again.Close()
}
