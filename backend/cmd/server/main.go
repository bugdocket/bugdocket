package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"time"

	"bugdocket/internal/httpapi"
	"bugdocket/internal/linear"
	"bugdocket/internal/slack"
	"bugdocket/internal/store"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	slog.SetDefault(log)

	dbURL, err := store.ResolveDatabaseURL()
	if err != nil {
		log.Error("database url", "err", err)
		os.Exit(1)
	}
	if _, err := store.ResolveSecretKey(); err != nil {
		log.Error("secret key", "err", err)
		os.Exit(1)
	}
	publicURL := getenv("PUBLIC_URL", "http://127.0.0.1:8080")
	listen := getenv("LISTEN", "127.0.0.1:8080")
	ingestURL := os.Getenv("INGEST_URL")
	ingestListen := os.Getenv("INGEST_LISTEN")
	if err := validateIngestConfig(listen, ingestListen, ingestURL); err != nil {
		log.Error("ingest listen", "err", err)
		os.Exit(1)
	}
	frontend := getenv("FRONTEND_ORIGIN", "http://localhost:5173")
	uiDir := os.Getenv("UI_DIR")

	ctx := context.Background()
	if err := store.Migrate(ctx, dbURL); err != nil {
		log.Error("migrate", "err", err)
		os.Exit(1)
	}
	st, err := store.Connect(ctx, dbURL)
	if err != nil {
		log.Error("db", "err", err)
		os.Exit(1)
	}
	defer st.Close()

	created, password, err := st.EnsureAdmin(ctx)
	if err != nil {
		log.Error("ensure admin", "err", err)
		os.Exit(1)
	}
	if created {
		log.Info("initial admin password", "email", store.AdminEmail, "password", password)
	}

	cli := slack.New()
	if u := os.Getenv("SLACK_API_BASE"); u != "" {
		cli.BaseURL = u
	}
	lin := linear.New()
	if u := os.Getenv("LINEAR_API_BASE"); u != "" {
		lin.BaseURL = u
	}
	srv := &httpapi.Server{Store: st, PublicURL: publicURL, IngestURL: ingestURL, Frontend: frontend, UIDir: uiDir, Log: log, Slack: cli, Linear: lin}
	errCh := make(chan error, 2)
	go func() {
		log.Info("bugdocket api listening", "addr", listen)
		s := &http.Server{Addr: listen, Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
		errCh <- s.ListenAndServe()
	}()
	if ingestListen != "" {
		go func() {
			log.Info("bugdocket ingest listening", "addr", ingestListen)
			s := &http.Server{Addr: ingestListen, Handler: srv.IngestHandler(), ReadHeaderTimeout: 10 * time.Second}
			errCh <- s.ListenAndServe()
		}()
	}
	if err := <-errCh; err != nil {
		log.Error("listen", "err", err)
		os.Exit(1)
	}
}

func validateIngestConfig(listen, ingestListen, ingestURL string) error {
	if ingestListen != "" && ingestListen == listen {
		return fmt.Errorf("INGEST_LISTEN must differ from LISTEN")
	}
	if ingestListen != "" && ingestURL == "" {
		return fmt.Errorf("INGEST_URL is required when INGEST_LISTEN is set")
	}
	if ingestURL == "" {
		return nil
	}
	u, err := url.Parse(ingestURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("INGEST_URL must be an absolute http or https URL")
	}
	return nil
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
