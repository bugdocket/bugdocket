package main

import "testing"

func TestValidateIngestConfig(t *testing.T) {
	t.Parallel()
	if err := validateIngestConfig("127.0.0.1:8080", "", ""); err != nil {
		t.Fatal(err)
	}
	if err := validateIngestConfig("127.0.0.1:8080", "", "https://ingest.internal"); err != nil {
		t.Fatal(err)
	}
	if err := validateIngestConfig("127.0.0.1:8080", "127.0.0.1:8081", ""); err == nil {
		t.Fatal("listen without url")
	}
	if err := validateIngestConfig("127.0.0.1:8080", "127.0.0.1:8080", "https://ingest.internal"); err == nil {
		t.Fatal("same address")
	}
	if err := validateIngestConfig("127.0.0.1:8080", "127.0.0.1:8081", "https://ingest.internal"); err != nil {
		t.Fatal(err)
	}
	if err := validateIngestConfig("127.0.0.1:8080", "", "ingest.internal"); err == nil {
		t.Fatal("relative url")
	}
}
