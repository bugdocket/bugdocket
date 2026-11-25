package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"bugdocket/internal/httpapi"
	"bugdocket/internal/store"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	slog.SetDefault(log)

	dbURL := getenv("DATABASE_URL", "postgres://bugdocket:bugdocket@127.0.0.1:5432/bugdocket?sslmode=disable")
	publicURL := getenv("PUBLIC_URL", "http://127.0.0.1:8080")
	listen := getenv("LISTEN", "127.0.0.1:8080")
	frontend := getenv("FRONTEND_ORIGIN", "http://localhost:5173")

	ctx := context.Background()
	migrations := os.Getenv("MIGRATIONS_DIR")
	if migrations == "" {
		migrations = findMigrations()
	}
	if err := store.Migrate(ctx, dbURL, migrations); err != nil {
		log.Error("migrate", "err", err)
		os.Exit(1)
	}
	st, err := store.Connect(ctx, dbURL)
	if err != nil {
		log.Error("db", "err", err)
		os.Exit(1)
	}
	defer st.Close()

	srv := &httpapi.Server{Store: st, PublicURL: publicURL, Frontend: frontend, Log: log}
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

func findMigrations() string {
	candidates := []string{"migrations", "backend/migrations"}
	for _, c := range candidates {
		if _, err := os.Stat(filepath.Join(c, "001_init.sql")); err == nil {
			return c
		}
	}
	return "migrations"
}
