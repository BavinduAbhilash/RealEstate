package api

import (
	"context"
	"hash/fnv"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/cryptogate/realestate/services/api-gateway/internal/api/shared"

	"github.com/cryptogate/realestate/packages/go-common/response"
)

const (
	limiterShardCount       = 64
	limiterCleanupInterval  = 256
	limiterCleanupBatchSize = 256
	overflowRateLimitKey    = "__overflow__"
)

type rateLimiter struct {
	limit           int
	window          time.Duration
	shards          []rateLimiterShard
	maxKeysPerShard int
}

type concurrencyLimiter struct {
	permits chan struct{}
}

type rateLimiterShard struct {
	Mu       sync.Mutex
	counters map[string]rateCounter
	requests uint64
}

type rateCounter struct {
	Count     int
	ResetTime time.Time
}

type rateDecision struct {
	Allowed   bool
	Limit     int
	Remaining int
	ResetIn   time.Duration
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	if limit <= 0 {
		limit = 60
	}
	if window <= 0 {
		window = time.Minute
	}
	limiter := &rateLimiter{
		limit:           limit,
		window:          window,
		shards:          make([]rateLimiterShard, limiterShardCount),
		maxKeysPerShard: envInt("RATE_LIMIT_MAX_KEYS_PER_SHARD", 1024),
	}
	for i := range limiter.shards {
		limiter.shards[i].counters = make(map[string]rateCounter)
	}
	return limiter
}

func newConcurrencyLimiter(limit int) *concurrencyLimiter {
	if limit <= 0 {
		limit = 1
	}
	return &concurrencyLimiter{permits: make(chan struct{}, limit)}
}

func (l *concurrencyLimiter) tryAcquire() bool {
	select {
	case l.permits <- struct{}{}:
		return true
	default:
		return false
	}
}

func (l *concurrencyLimiter) release() {
	<-l.permits
}

func (l *rateLimiter) allow(key string, now time.Time) bool {
	return l.take(key, now).Allowed
}

func (l *rateLimiter) take(key string, now time.Time) rateDecision {
	shard := &l.shards[rateLimitShard(key)]
	shard.Mu.Lock()
	defer shard.Mu.Unlock()

	shard.requests++
	if shard.requests%limiterCleanupInterval == 0 {
		cleanupExpiredCounters(shard, now, limiterCleanupBatchSize)
	}
	if _, exists := shard.counters[key]; !exists && len(shard.counters) >= l.maxKeysPerShard {
		cleanupExpiredCounters(shard, now, limiterCleanupBatchSize)
		if len(shard.counters) >= l.maxKeysPerShard {
			key = overflowRateLimitKey
		}
	}

	counter := shard.counters[key]
	if counter.ResetTime.IsZero() || !counter.ResetTime.After(now) {
		counter = rateCounter{ResetTime: now.Add(l.window)}
	}
	counter.Count++
	shard.counters[key] = counter

	remaining := l.limit - counter.Count
	if remaining < 0 {
		remaining = 0
	}
	return rateDecision{
		Allowed:   counter.Count <= l.limit,
		Limit:     l.limit,
		Remaining: remaining,
		ResetIn:   counter.ResetTime.Sub(now),
	}
}

func cleanupExpiredCounters(shard *rateLimiterShard, now time.Time, limit int) {
	inspected := 0
	for candidate, counter := range shard.counters {
		if !counter.ResetTime.After(now) {
			delete(shard.counters, candidate)
		}
		inspected++
		if inspected >= limit {
			return
		}
	}
}

func rateLimitShard(key string) uint32 {
	hasher := fnv.New32a()
	_, _ = hasher.Write([]byte(key))
	return hasher.Sum32() % limiterShardCount
}

func (api *API) rateLimit(class TrafficClass, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		limiter := api.limiters[class]
		if limiter == nil {
			next.ServeHTTP(w, r)
			return
		}
		key := api.rateLimitKey(r)
		decision := limiter.take(string(class)+":"+key, time.Now().UTC())
		writeRateLimitHeaders(w, class, decision)
		if !decision.Allowed {
			response.WriteError(w, r, http.StatusTooManyRequests, "RATE_LIMITED", "request quota exceeded", map[string]any{
				"policy":      class,
				"retry_after": resetSeconds(decision.ResetIn),
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (api *API) limitConcurrency(class TrafficClass, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		limiter := api.concurrency[class]
		if limiter == nil {
			next.ServeHTTP(w, r)
			return
		}
		if !limiter.tryAcquire() {
			w.Header().Set("Retry-After", "1")
			response.WriteError(w, r, http.StatusServiceUnavailable, "OVERLOADED", "route concurrency capacity is temporarily exhausted", map[string]any{
				"traffic_class": class,
			})
			return
		}
		defer limiter.release()
		next.ServeHTTP(w, r)
	})
}

func writeRateLimitHeaders(w http.ResponseWriter, class TrafficClass, decision rateDecision) {
	reset := resetSeconds(decision.ResetIn)
	limit := strconv.Itoa(decision.Limit)
	remaining := strconv.Itoa(decision.Remaining)
	w.Header().Set("RateLimit-Policy", `"`+string(class)+`";q=`+limit+`;w=60`)
	w.Header().Set("RateLimit", `"`+string(class)+`";r=`+remaining+`;t=`+strconv.Itoa(reset))
	// Keep the broadly deployed legacy fields while the IETF RateLimit draft stabilizes.
	w.Header().Set("X-RateLimit-Limit", limit)
	w.Header().Set("X-RateLimit-Remaining", remaining)
	w.Header().Set("X-RateLimit-Reset", strconv.Itoa(reset))
	if !decision.Allowed {
		w.Header().Set("Retry-After", strconv.Itoa(reset))
	}
}

func resetSeconds(duration time.Duration) int {
	seconds := int(math.Ceil(duration.Seconds()))
	if seconds < 1 {
		return 1
	}
	return seconds
}

func (api *API) rateLimitKey(r *http.Request) string {
	if principal := shared.CurrentPrincipal(r); principal != nil && principal.UID != "" {
		return "subject:" + principal.UID
	}
	return "source:" + api.sourceIP(r)
}

func (api *API) sourceIP(r *http.Request) string {
	if api.trustProxyHeaders && trustedProxyPeer(r.RemoteAddr, api.trustedProxyNets) {
		if forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); forwarded != "" {
			return strings.TrimSpace(strings.Split(forwarded, ",")[0])
		}
		if realIP := strings.TrimSpace(r.Header.Get("X-Real-IP")); realIP != "" {
			return realIP
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return r.RemoteAddr
	}
	return "anonymous"
}

func parseTrustedProxyCIDRs(raw string) []*net.IPNet {
	var networks []*net.IPNet
	for _, value := range strings.Split(raw, ",") {
		candidate := strings.TrimSpace(value)
		if candidate == "" {
			continue
		}
		if ip := net.ParseIP(candidate); ip != nil {
			bits := 128
			if ip.To4() != nil {
				bits = 32
			}
			networks = append(networks, &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)})
			continue
		}
		_, network, err := net.ParseCIDR(candidate)
		if err == nil {
			networks = append(networks, network)
		}
	}
	return networks
}

func trustedProxyPeer(remoteAddr string, networks []*net.IPNet) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(strings.TrimSpace(host))
	if ip == nil {
		return false
	}
	for _, network := range networks {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

func maxBodyBytes(limit int64, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > limit {
			response.WriteError(w, r, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "request body exceeds route limit", map[string]any{"max_bytes": limit})
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		next.ServeHTTP(w, r)
	})
}

func requestTimeout(timeout time.Duration, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func envInt(key string, fallback int) int {
	raw := strings.TrimSpace(getenv(key))
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

var getenv = func(key string) string {
	return envLookup(key)
}
