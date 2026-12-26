package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"bugdocket/internal/httpapi"
	"bugdocket/internal/linear"
	"bugdocket/internal/slack"
	"bugdocket/internal/store"
	"bugdocket/internal/version"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	slog.SetDefault(log)
	if err := run(log); err != nil {
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	log.Info("bugdocket", "version", version.Version)
	dbURL, err := store.ResolveDatabaseURL()
	if err != nil {
		log.Error("database url", "err", err)
		return err
	}
	if _, err := store.ResolveSecretKey(); err != nil {
		log.Error("secret key", "err", err)
		return err
	}
	publicURL := getenv("PUBLIC_URL", "http://127.0.0.1:8080")
	listen := getenv("LISTEN", "127.0.0.1:8080")
	ingestURL := os.Getenv("INGEST_URL")
	ingestListen := os.Getenv("INGEST_LISTEN")
	if err := validateIngestConfig(listen, ingestListen, ingestURL); err != nil {
		log.Error("ingest listen", "err", err)
		return err
	}
	frontend := getenv("FRONTEND_ORIGIN", "http://localhost:5173")
	uiDir := os.Getenv("UI_DIR")

	ctx := context.Background()
	if err := store.Migrate(ctx, dbURL); err != nil {
		log.Error("migrate", "err", err)
		return err
	}
	st, err := store.Connect(ctx, dbURL)
	if err != nil {
		log.Error("db", "err", err)
		return err
	}
	defer st.Close()

	created, password, err := st.EnsureAdmin(ctx)
	if err != nil {
		log.Error("ensure admin", "err", err)
		return err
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
	srv.StartLinearPoller(context.Background(), linearPollInterval())
	public := &http.Server{Addr: listen, Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	listeners := []namedListener{{name: "bugdocket api listening", srv: public}}
	if ingestListen != "" {
		ingest := &http.Server{Addr: ingestListen, Handler: srv.IngestHandler(), ReadHeaderTimeout: 10 * time.Second}
		listeners = append(listeners, namedListener{name: "bugdocket ingest listening", srv: ingest})
	}
	if err := serve(log, listeners...); err != nil {
		log.Error("listen", "err", err)
		return err
	}
	return nil
}

type namedListener struct {
	name string
	srv  *http.Server
}

// serve binds every listener before accepting. A bind or serve error shuts the
// others down and returns, so the caller can close the database.
func serve(log *slog.Logger, listeners ...namedListener) error {
	type bound struct {
		name string
		ln   net.Listener
		srv  *http.Server
	}
	opened := make([]bound, 0, len(listeners))
	closeOpened := func() {
		for _, b := range opened {
			_ = b.ln.Close()
		}
	}
	for _, l := range listeners {
		ln, err := net.Listen("tcp", l.srv.Addr)
		if err != nil {
			closeOpened()
			return err
		}
		opened = append(opened, bound{name: l.name, ln: ln, srv: l.srv})
	}
	for _, b := range opened {
		log.Info(b.name, "addr", b.ln.Addr().String())
	}
	errCh := make(chan error, len(opened))
	for _, b := range opened {
		go func(b bound) {
			err := b.srv.Serve(b.ln)
			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				errCh <- err
			}
		}(b)
	}
	err := <-errCh
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, b := range opened {
		_ = b.srv.Shutdown(ctx)
	}
	return err
}

func validateIngestConfig(listen, ingestListen, ingestURL string) error {
	if ingestListen != "" {
		if err := distinctListeners(listen, ingestListen); err != nil {
			return err
		}
	}
	if ingestListen != "" && ingestURL == "" {
		return fmt.Errorf("INGEST_URL is required when INGEST_LISTEN is set")
	}
	if ingestURL == "" {
		return nil
	}
	return validateIngestURL(ingestURL)
}

func distinctListeners(listen, ingestListen string) error {
	lh, lp, err := net.SplitHostPort(listen)
	if err != nil {
		return fmt.Errorf("LISTEN: %w", err)
	}
	ih, ip, err := net.SplitHostPort(ingestListen)
	if err != nil {
		return fmt.Errorf("INGEST_LISTEN: %w", err)
	}
	if lp == ip && (lh == ih || (unspecifiedHost(lh) && unspecifiedHost(ih))) {
		return fmt.Errorf("INGEST_LISTEN must differ from LISTEN")
	}
	return nil
}

func unspecifiedHost(host string) bool {
	if host == "" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsUnspecified()
}

func validateIngestURL(raw string) error {
	u, err := url.Parse(raw)
	pathOK := err == nil && (u.Path == "" || u.Path == "/")
	origin := err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && u.User == nil && u.RawQuery == "" && u.Fragment == "" && pathOK
	if !origin {
		return fmt.Errorf("INGEST_URL must be an http or https origin")
	}
	return nil
}

func linearPollInterval() time.Duration {
	raw := strings.TrimSpace(os.Getenv("LINEAR_POLL_INTERVAL"))
	if raw == "" {
		return 30 * time.Second
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return 30 * time.Second
	}
	return d
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
