package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"bugdocket/internal/httpapi"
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
	srv := &httpapi.Server{Store: st, PublicURL: publicURL, Frontend: frontend, UIDir: uiDir, Log: log, Slack: cli}
	log.Info("bugdocket api listening", "addr", listen)
	s := &http.Server{Addr: listen, Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	if err := s.ListenAndServe(); err != nil {
		log.Error("listen", "err", err)
		os.Exit(1)
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
