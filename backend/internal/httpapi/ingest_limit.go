package httpapi

import (
	"sync"
	"time"
)

const defaultIngestRateLimit = 600

type ingestWindow struct {
	n     int
	reset time.Time
}

type ingestLimiter struct {
	mu      sync.Mutex
	windows map[string]*ingestWindow
}

func (s *Server) ingestLimit() int {
	if s.IngestRateLimit > 0 {
		return s.IngestRateLimit
	}
	return defaultIngestRateLimit
}

func (s *Server) allowIngest(key, ip string) (retryAfter int, ok bool) {
	s.ingestOnce.Do(func() {
		if s.ingestLim == nil {
			s.ingestLim = &ingestLimiter{windows: map[string]*ingestWindow{}}
		}
	})
	limit := s.ingestLimit()
	now := time.Now()
	s.ingestLim.mu.Lock()
	defer s.ingestLim.mu.Unlock()
	if retry, allowed := s.ingestLim.hit("ip:"+ip, limit, now); !allowed {
		return retry, false
	}
	if key != "" {
		if retry, allowed := s.ingestLim.hit("key:"+key, limit, now); !allowed {
			return retry, false
		}
	}
	return 0, true
}

func (l *ingestLimiter) hit(bucket string, limit int, now time.Time) (int, bool) {
	w := l.windows[bucket]
	if w == nil || !now.Before(w.reset) {
		l.windows[bucket] = &ingestWindow{n: 1, reset: now.Add(time.Minute)}
		return 0, true
	}
	if w.n >= limit {
		retry := int(w.reset.Sub(now).Seconds())
		if retry < 1 {
			retry = 1
		}
		return retry, false
	}
	w.n++
	return 0, true
}
