package httpapi

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bugdocket/internal/slack"
)

func TestNotifySlackEnqueuesWithLink(t *testing.T) {
	t.Parallel()
	got := make(chan slack.NotifyJob, 1)
	srv := &Server{Frontend: "http://localhost:5173"}
	q := slack.NewSender(func(_ context.Context, job slack.NotifyJob) error {
		got <- job
		return nil
	})
	q.Interval = time.Millisecond
	srv.outbound = q
	srv.notifySlack(&slack.NotifyJob{
		Token: "xoxb-t", Channel: "C1", Kind: slack.KindNew, PublicID: "PAY-4",
	})
	select {
	case job := <-got:
		if job.Link != "http://localhost:5173/issues/PAY-4" {
			t.Fatalf("link %q", job.Link)
		}
	case <-time.After(time.Second):
		t.Fatal("notify was not queued")
	}
}

func TestDeliverSlackLogsRejection(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":false,"error":"channel_not_found"}`))
	}))
	t.Cleanup(ts.Close)
	var buf bytes.Buffer
	cli := slack.New()
	cli.BaseURL = ts.URL
	cli.HTTP = ts.Client()
	srv := &Server{Log: slog.New(slog.NewTextHandler(&buf, nil)), Slack: cli}
	err := srv.deliverSlack(context.Background(), slack.NotifyJob{
		Token: "xoxb-secret", Channel: "C1", Kind: slack.KindNew, PublicID: "PAY-7",
	})
	if err == nil {
		t.Fatal("expected error")
	}
	text := buf.String()
	if !strings.Contains(text, "slack notify dropped") || !strings.Contains(text, "PAY-7") || !strings.Contains(text, "channel_not_found") {
		t.Fatalf("log %s", text)
	}
	if strings.Contains(text, "xoxb-secret") {
		t.Fatalf("log leaked token %s", text)
	}
}
