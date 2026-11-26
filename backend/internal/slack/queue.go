package slack

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"
)

// defaultQueueLimit is how many jobs may wait on one channel, not counting
// the one currently being sent. A card is a couple of kilobytes, so a full
// lane is about a megabyte and a few minutes of posts at one per second.
const defaultQueueLimit = 200

// Sender paces Slack posts to one message per second per channel.
//
// Slack allows about one chat.postMessage per second per channel. A faster
// burst is often accepted and then hidden ("not displaying some messages").
// The queue stays on that documented rate instead of using the burst
// allowance. Each channel has its own lane, so projects that post to
// different channels do not wait on each other. Thread replies use the same
// lane: they are chat.postMessage calls too.
//
// The queue lives in memory. Each lane holds at most Limit jobs (default
// 200) plus the one in flight. Past that, Enqueue logs and drops the job.
// The issue is already stored; only the Slack message is skipped, and memory
// stays flat however fast ingest runs. A restart drops whatever is still
// queued. The worker for a channel stays up for the life of the process.
// Another replica paces on its own and can still burst a channel this
// process shares.
//
// HTTP 429 is retried inside Client, around that single Web API call.
type Sender struct {
	// Interval is the gap between posts on one channel. Zero means one second.
	// Set it before the first Enqueue; the lane copies it when the worker starts.
	Interval time.Duration
	// Limit is the waiting-job cap per channel. Zero means defaultQueueLimit.
	Limit int
	// Log receives drop warnings. Nil uses slog.Default.
	Log *slog.Logger
	// Send delivers one job. It should log its own post failures. A nil Send
	// is logged and the job is dropped.
	Send func(context.Context, NotifyJob) error

	// sleep is the gap between posts. Nil uses time.Sleep. Tests set it.
	sleep func(time.Duration)

	mu    sync.Mutex
	lanes map[string]*lane
}

type lane struct {
	ch chan NotifyJob
}

// NewSender returns a pacer that calls send for each job.
func NewSender(send func(context.Context, NotifyJob) error) *Sender {
	return &Sender{
		Interval: time.Second,
		Limit:    defaultQueueLimit,
		Send:     send,
		lanes:    map[string]*lane{},
	}
}

// Enqueue hands job to its channel lane. It does not block. A job with no
// token or channel is Slack being off, so it is ignored. A full lane logs
// and drops this job.
func (s *Sender) Enqueue(job NotifyJob) {
	if s == nil || strings.TrimSpace(job.Token) == "" || strings.TrimSpace(job.Channel) == "" {
		return
	}
	job.Channel = strings.TrimSpace(job.Channel)
	ln := s.lane(job.Channel)
	select {
	case ln.ch <- job:
	default:
		s.log().Warn("slack notify dropped",
			"reason", "queue full",
			"issue", job.PublicID,
			"channel", job.Channel,
			"kind", string(job.Kind),
			"limit", cap(ln.ch),
		)
	}
}

// lane returns the channel's queue, starting its worker on first use.
func (s *Sender) lane(channel string) *lane {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lanes == nil {
		s.lanes = map[string]*lane{}
	}
	if ln, ok := s.lanes[channel]; ok {
		return ln
	}
	limit := s.Limit
	if limit <= 0 {
		limit = defaultQueueLimit
	}
	interval := s.Interval
	if interval <= 0 {
		interval = time.Second
	}
	ln := &lane{ch: make(chan NotifyJob, limit)}
	s.lanes[channel] = ln
	go s.run(ln, interval)
	return ln
}

func (s *Sender) run(ln *lane, interval time.Duration) {
	for job := range ln.ch {
		start := time.Now()
		s.deliver(job)
		// Pace after a failure too, so a rejected burst does not tight-loop.
		if wait := interval - time.Since(start); wait > 0 {
			s.pause(wait)
		}
	}
}

func (s *Sender) deliver(job NotifyJob) {
	defer func() {
		if r := recover(); r != nil {
			s.log().Error("slack notify dropped",
				"reason", "panic",
				"issue", job.PublicID,
				"channel", job.Channel,
				"kind", string(job.Kind),
				"panic", r,
			)
		}
	}()
	if s.Send == nil {
		s.log().Error("slack notify dropped",
			"reason", "no deliver func",
			"issue", job.PublicID,
			"channel", job.Channel,
			"kind", string(job.Kind),
		)
		return
	}
	// Send logs a failed post. The pacer only logs drops of its own.
	_ = s.Send(context.Background(), job)
}

func (s *Sender) pause(d time.Duration) {
	if s.sleep != nil {
		s.sleep(d)
		return
	}
	time.Sleep(d)
}

func (s *Sender) log() *slog.Logger {
	if s != nil && s.Log != nil {
		return s.Log
	}
	return slog.Default()
}
