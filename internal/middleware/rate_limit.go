package middleware

import (
	"context"
	"crypto/rand"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"

	internalredis "github.com/conceptcodes/fragment-go/internal/redis"
)

// ---------------------------------------------------------------------------
// windowLimiter — common interface used internally by PerPathRateLimiter.
// ---------------------------------------------------------------------------

type windowLimiter interface {
	// allow returns true if the request identified by key should be allowed.
	allow(ctx context.Context, key string) bool
}

// ---------------------------------------------------------------------------
// RateLimiter — in-memory, single-process limiter (used in tests & as
// a standalone middleware when Redis is not available).
// ---------------------------------------------------------------------------

type RateLimiter struct {
	mu          sync.Mutex
	requests    map[string][]time.Time
	limit       int
	window      time.Duration
	blockedIPs  map[string]time.Time
	blockWindow time.Duration
	log         *zerolog.Logger
}

func NewRateLimiter(log *zerolog.Logger, limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		requests:    make(map[string][]time.Time),
		limit:       limit,
		window:      window,
		blockedIPs:  make(map[string]time.Time),
		blockWindow: 5 * time.Minute,
		log:         log,
	}
}

func (rl *RateLimiter) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := getClientIP(r)

		if rl.isBlocked(ip) {
			rl.log.Warn().Str("ip", ip).Msg("Rate limited request from blocked IP")
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}

		if !rl.allow(ip) {
			rl.log.Warn().Str("ip", ip).Str("path", r.URL.Path).Msg("Rate limit exceeded")
			rl.blockIP(ip)
			w.Header().Set("Retry-After", "300")
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (rl *RateLimiter) allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-rl.window)

	reqs := rl.requests[ip]
	n := 0
	for _, t := range reqs {
		if t.After(cutoff) {
			reqs[n] = t
			n++
		}
	}
	reqs = reqs[:n]

	if n >= rl.limit {
		rl.requests[ip] = reqs
		return false
	}

	rl.requests[ip] = append(reqs, now)
	return true
}

// isBlocked uses a single write-lock to avoid the fragile RLock→Lock upgrade
// pattern that was previously a panic risk.
func (rl *RateLimiter) isBlocked(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	if blockTime, exists := rl.blockedIPs[ip]; exists {
		if time.Since(blockTime) <= rl.blockWindow {
			return true
		}
		// Block window expired — clean up in place.
		delete(rl.blockedIPs, ip)
	}
	return false
}

func (rl *RateLimiter) blockIP(ip string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	rl.blockedIPs[ip] = time.Now()
	rl.log.Info().Str("ip", ip).Msg("IP blocked due to rate limit violations")
}

// ---------------------------------------------------------------------------
// inMemoryWindowLimiter — adapts RateLimiter to the windowLimiter interface
// so PerPathRateLimiter can use it transparently.
// ---------------------------------------------------------------------------

type inMemoryWindowLimiter struct {
	rl *RateLimiter
}

func newInMemoryWindowLimiter(log *zerolog.Logger, limit int, window time.Duration) *inMemoryWindowLimiter {
	return &inMemoryWindowLimiter{rl: NewRateLimiter(log, limit, window)}
}

func (l *inMemoryWindowLimiter) allow(_ context.Context, key string) bool {
	return l.rl.allow(key)
}

// ---------------------------------------------------------------------------
// redisWindowLimiter — distributed sliding-window limiter backed by Redis.
//
// Algorithm: sorted-set per key; score = Unix milliseconds of each request.
// A Lua script atomically trims the old window, counts, and conditionally adds.
// ---------------------------------------------------------------------------

const slidingWindowLua = `
local key     = KEYS[1]
local now     = tonumber(ARGV[1])
local win_ms  = tonumber(ARGV[2])
local limit   = tonumber(ARGV[3])
local member  = ARGV[4]

redis.call('ZREMRANGEBYSCORE', key, '-inf', now - win_ms)
local count = redis.call('ZCARD', key)

if count >= limit then
  return 0
end

redis.call('ZADD', key, now, member)
redis.call('PEXPIRE', key, win_ms + 1000)
return 1
`

type redisWindowLimiter struct {
	client *goredis.Client
	script *goredis.Script
	limit  int
	window time.Duration
	log    *zerolog.Logger
}

func newRedisWindowLimiter(rc *internalredis.Client, limit int, window time.Duration, log *zerolog.Logger) *redisWindowLimiter {
	return &redisWindowLimiter{
		client: rc.GetClient(),
		script: goredis.NewScript(slidingWindowLua),
		limit:  limit,
		window: window,
		log:    log,
	}
}

func (l *redisWindowLimiter) allow(ctx context.Context, key string) bool {
	now := time.Now().UnixMilli()
	member := fmt.Sprintf("%d-%s", now, reqNonce())

	res, err := l.script.Run(
		ctx,
		l.client,
		[]string{"rl:" + key},
		now,
		l.window.Milliseconds(),
		l.limit,
		member,
	).Int()
	if err != nil {
		// Fail open on Redis errors so a Redis outage doesn't take down the service.
		l.log.Warn().Err(err).Str("key", key).Msg("Redis rate limiter error, failing open")
		return true
	}
	return res == 1
}

// reqNonce returns 4 random bytes as a hex string for unique sorted-set members.
func reqNonce() string {
	b := make([]byte, 4)
	rand.Read(b) //nolint:errcheck // crypto/rand.Read never returns an error on supported platforms
	return fmt.Sprintf("%x", b)
}

// ---------------------------------------------------------------------------
// PerPathRateLimiter — per-IP, per-path rate limiting with a global fallback.
// Uses Redis when available, in-memory otherwise.
// ---------------------------------------------------------------------------

type PerPathRateLimiter struct {
	globalLimiter windowLimiter
	pathLimits    map[string]windowLimiter
	mu            sync.RWMutex
	log           *zerolog.Logger
}

// NewPerPathRateLimiter constructs a PerPathRateLimiter. Pass a non-nil
// *internalredis.Client to use the distributed Redis backend; pass nil to fall
// back to in-process memory (suitable for single-replica deployments or tests).
func NewPerPathRateLimiter(log *zerolog.Logger, rc *internalredis.Client) *PerPathRateLimiter {
	newLimiter := func(limit int, window time.Duration) windowLimiter {
		if rc != nil {
			return newRedisWindowLimiter(rc, limit, window, log)
		}
		return newInMemoryWindowLimiter(log, limit, window)
	}

	return &PerPathRateLimiter{
		globalLimiter: newLimiter(100, time.Minute), // 100 req/min per IP globally
		pathLimits: map[string]windowLimiter{
			"/admin/login": newLimiter(5, time.Minute),  // 5 login attempts/min
			"/ws":          newLimiter(50, time.Minute), // 50 WS upgrades/min
		},
		log: log,
	}
}

func (pprl *PerPathRateLimiter) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ip := getClientIP(r)
		path := r.URL.Path

		// Apply global per-IP limit.
		if !pprl.globalLimiter.allow(ctx, "global:"+ip) {
			pprl.log.Warn().Str("ip", ip).Str("path", path).Msg("Global rate limit exceeded")
			w.Header().Set("Retry-After", "60")
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}

		// Apply path-specific limit when one exists.
		pprl.mu.RLock()
		limiter, hasLimit := pprl.pathLimits[path]
		pprl.mu.RUnlock()

		if hasLimit && !limiter.allow(ctx, path+":"+ip) {
			pprl.log.Warn().Str("ip", ip).Str("path", path).Msg("Path-specific rate limit exceeded")
			w.Header().Set("Retry-After", "60")
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// ---------------------------------------------------------------------------
// getClientIP — shared IP extraction helper used across middleware.
// ---------------------------------------------------------------------------

func getClientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		if ip := strings.TrimSpace(strings.Split(forwarded, ",")[0]); ip != "" {
			return ip
		}
	}
	if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		if ip := strings.TrimSpace(realIP); ip != "" {
			return ip
		}
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}
