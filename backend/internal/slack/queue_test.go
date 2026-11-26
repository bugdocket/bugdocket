package slack

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
)

type lockBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockBuf) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockBuf) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

func TestSenderPacesOneChannel(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var slept []time.Duration
	done := make(chan struct{})
	s := NewSender(func(context.Context, NotifyJob) error { return nil })
	s.Interval = time.Second
	s.sleep = func(d time.Duration) {
		mu.Lock()
		slept = append(slept, d)
		n := len(slept)
		mu.Unlock()
		if n == 3 {
			close(done)
		}
	}
	for i := 0; i < 3; i++ {
		s.Enqueue(NotifyJob{Token: "xoxb-t", Channel: "C1", PublicID: fmt.Sprintf("P-%d", i), Kind: KindNew})
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("paced sends did not finish")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(slept) != 3 {
		t.Fatalf("sleeps %d", len(slept))
	}
	for _, d := range slept {
		if d > time.Second || d < time.Second-50*time.Millisecond {
			t.Fatalf("gap %s", d)
		}
	}
}

func TestSenderLanesRunInParallel(t *testing.T) {
	t.Parallel()
	entered := make(chan string, 2)
	release := make(chan struct{})
	s := NewSender(func(_ context.Context, job NotifyJob) error {
		entered <- job.Channel
		<-release
		return nil
	})
	s.Interval = time.Hour
	s.Enqueue(NotifyJob{Token: "xoxb-t", Channel: "C1", PublicID: "A", Kind: KindNew})
	s.Enqueue(NotifyJob{Token: "xoxb-t", Channel: "C2", PublicID: "B", Kind: KindNew})
	var got []string
	timeout := time.After(2 * time.Second)
	for len(got) < 2 {
		select {
		case ch := <-entered:
			got = append(got, ch)
		case <-timeout:
			t.Fatalf("lanes did not run together, got %v", got)
		}
	}
	close(release)
}

func TestSenderDropsWhenFull(t *testing.T) {
	t.Parallel()
	inSend := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	var mu sync.Mutex
	var sent []string
	s := NewSender(func(_ context.Context, job NotifyJob) error {
		once.Do(func() { close(inSend) })
		<-release
		mu.Lock()
		sent = append(sent, job.PublicID)
		mu.Unlock()
		return nil
	})
	s.Limit = 1
	s.sleep = func(time.Duration) {}
	var buf lockBuf
	s.Log = slog.New(slog.NewTextHandler(&buf, nil))
	s.Enqueue(NotifyJob{Token: "xoxb-secret", Channel: "C1", Kind: KindNew, PublicID: "PAY-1"})
	select {
	case <-inSend:
	case <-time.After(2 * time.Second):
		t.Fatal("worker did not take the first job")
	}
	s.Enqueue(NotifyJob{Token: "xoxb-secret", Channel: "C1", Kind: KindNew, PublicID: "PAY-2"})
	s.Enqueue(NotifyJob{Token: "xoxb-secret", Channel: "C1", Kind: KindNew, PublicID: "PAY-3"})
	text := buf.String()
	if !strings.Contains(text, "queue full") || !strings.Contains(text, "PAY-3") {
		t.Fatalf("log %s", text)
	}
	if strings.Contains(text, "PAY-1") || strings.Contains(text, "xoxb-secret") {
		t.Fatalf("log leaked %s", text)
	}
	close(release)
	deadline := time.Now().Add(2 * time.Second)
	var got []string
	for time.Now().Before(deadline) {
		mu.Lock()
		got = append([]string(nil), sent...)
		mu.Unlock()
		if len(got) >= 2 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(30 * time.Millisecond)
	mu.Lock()
	got = append([]string(nil), sent...)
	mu.Unlock()
	if strings.Join(got, ",") != "PAY-1,PAY-2" {
		t.Fatalf("delivered %v; PAY-3 was logged as dropped", got)
	}
}

func TestSenderSerializesOneChannel(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	started := make(chan struct{})
	done := make(chan struct{})
	var mu sync.Mutex
	var order []string
	s := NewSender(func(_ context.Context, job NotifyJob) error {
		mu.Lock()
		order = append(order, "start "+job.PublicID)
		mu.Unlock()
		if job.PublicID == "PAY-1" {
			close(started)
			<-release
		}
		mu.Lock()
		order = append(order, "end "+job.PublicID)
		if job.PublicID == "PAY-2" {
			close(done)
		}
		mu.Unlock()
		return nil
	})
	s.Interval = time.Second
	s.sleep = func(time.Duration) {
		mu.Lock()
		order = append(order, "sleep")
		mu.Unlock()
	}
	s.Enqueue(NotifyJob{Token: "xoxb-t", Channel: "C1", Kind: KindNew, PublicID: "PAY-1"})
	s.Enqueue(NotifyJob{Token: "xoxb-t", Channel: "C1", Kind: KindRegression, PublicID: "PAY-2"})
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("first send did not start")
	}
	mu.Lock()
	during := strings.Join(order, ",")
	mu.Unlock()
	if during != "start PAY-1" {
		t.Fatalf("second send overlapped the first: %s", during)
	}
	close(release)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("second send did not finish")
	}
	mu.Lock()
	got := strings.Join(order, ",")
	mu.Unlock()
	const want = "start PAY-1,end PAY-1,sleep,start PAY-2,end PAY-2"
	if got != want && !strings.HasPrefix(got, want+",") {
		t.Fatalf("order %s", got)
	}
}

func TestSenderDoesNotPadASlowSend(t *testing.T) {
	t.Parallel()
	done := make(chan struct{})
	var mu sync.Mutex
	var order []string
	s := NewSender(func(_ context.Context, job NotifyJob) error {
		if job.PublicID == "PAY-1" {
			time.Sleep(80 * time.Millisecond)
		}
		mu.Lock()
		order = append(order, job.PublicID)
		if job.PublicID == "PAY-2" {
			close(done)
		}
		mu.Unlock()
		return nil
	})
	s.Interval = 30 * time.Millisecond
	s.sleep = func(time.Duration) {
		mu.Lock()
		order = append(order, "sleep")
		mu.Unlock()
	}
	s.Enqueue(NotifyJob{Token: "xoxb-t", Channel: "C1", Kind: KindNew, PublicID: "PAY-1"})
	s.Enqueue(NotifyJob{Token: "xoxb-t", Channel: "C1", Kind: KindNew, PublicID: "PAY-2"})
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("second send did not finish")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(order) < 2 || order[0] != "PAY-1" || order[1] != "PAY-2" {
		t.Fatalf("order %v", order)
	}
}

func TestSenderLogsPanicAndContinues(t *testing.T) {
	t.Parallel()
	var n int
	var mu sync.Mutex
	done := make(chan struct{})
	s := NewSender(func(context.Context, NotifyJob) error {
		mu.Lock()
		n++
		cur := n
		mu.Unlock()
		if cur == 1 {
			panic("boom")
		}
		close(done)
		return nil
	})
	s.sleep = func(time.Duration) {}
	var buf lockBuf
	s.Log = slog.New(slog.NewTextHandler(&buf, nil))
	s.Enqueue(NotifyJob{Token: "xoxb-t", Channel: "C1", PublicID: "PAY-1", Kind: KindNew})
	s.Enqueue(NotifyJob{Token: "xoxb-t", Channel: "C1", PublicID: "PAY-2", Kind: KindNew})
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("worker died after panic")
	}
	text := buf.String()
	if !strings.Contains(text, "panic") || !strings.Contains(text, "PAY-1") {
		t.Fatalf("log %s", text)
	}
	if strings.Contains(text, "xoxb-t") {
		t.Fatalf("log leaked token %s", text)
	}
}

func TestSenderLogsMissingDeliver(t *testing.T) {
	t.Parallel()
	s := NewSender(nil)
	s.sleep = func(time.Duration) {}
	var buf lockBuf
	s.Log = slog.New(slog.NewTextHandler(&buf, nil))
	s.Enqueue(NotifyJob{Token: "xoxb-t", Channel: "C1", PublicID: "PAY-1", Kind: KindRegression})
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		text := buf.String()
		if strings.Contains(text, "no deliver func") && strings.Contains(text, "PAY-1") {
			if strings.Contains(text, "xoxb-t") {
				t.Fatalf("log leaked token %s", text)
			}
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("log %s", buf.String())
}

func TestSenderIgnoresUnconfigured(t *testing.T) {
	t.Parallel()
	called := make(chan struct{}, 1)
	s := NewSender(func(context.Context, NotifyJob) error {
		called <- struct{}{}
		return nil
	})
	s.Enqueue(NotifyJob{Channel: "C1", PublicID: "PAY-1"})
	s.Enqueue(NotifyJob{Token: "xoxb-t", PublicID: "PAY-2"})
	select {
	case <-called:
		t.Fatal("sent a job with Slack off")
	case <-time.After(40 * time.Millisecond):
	}
}
