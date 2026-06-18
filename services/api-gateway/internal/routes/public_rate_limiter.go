package routes

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/response"
)

type rateLimiter struct {
	mu       sync.Mutex
	limit    int
	window   time.Duration
	counters map[string]rateCounter
}

type rateCounter struct {
	Count     int
	ResetTime time.Time
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	if limit <= 0 {
		limit = 60
	}
	if window <= 0 {
		window = time.Minute
	}
	return &rateLimiter{limit: limit, window: window, counters: map[string]rateCounter{}}
}

func (l *rateLimiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	counter := l.counters[key]
	if counter.ResetTime.IsZero() || now.After(counter.ResetTime) {
		counter = rateCounter{ResetTime: now.Add(l.window)}
	}
	counter.Count++
	l.counters[key] = counter
	return counter.Count <= l.limit
}

func (api *API) rateLimitPublic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := publicRateLimitKey(r)
		if !api.publicLimiter.allow(key, time.Now().UTC()) {
			response.WriteError(w, r, http.StatusTooManyRequests, "RATE_LIMITED", "too many public requests", nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func publicRateLimitKey(r *http.Request) string {
	if forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); forwarded != "" {
		return strings.TrimSpace(strings.Split(forwarded, ",")[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return r.RemoteAddr
	}
	if visitor := strings.TrimSpace(r.Header.Get("X-Visitor-ID")); visitor != "" {
		return visitor
	}
	return "anonymous"
}
