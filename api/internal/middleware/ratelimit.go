// Package middleware holds custom HTTP middleware for the OpenGoods API.
package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"

	chimw "github.com/go-chi/chi/v5/middleware"
)

// RateLimiter is an in-memory, per-client token-bucket limiter. It needs no
// external dependency (Redis), which keeps local runs and CI simple. A
// Redis-backed limiter can replace it later for multi-instance deployments.
type RateLimiter struct {
	rate   float64 // tokens refilled per second
	burst  float64 // maximum bucket capacity
	mu     sync.Mutex
	bucket map[string]*tokenBucket
	now    func() time.Time // injectable clock for tests
}

type tokenBucket struct {
	tokens float64
	last   time.Time
}

// NewRateLimiter builds a limiter allowing `rate` requests/second per client
// with a burst capacity. Non-positive values disable limiting.
func NewRateLimiter(rate, burst float64) *RateLimiter {
	return &RateLimiter{
		rate:   rate,
		burst:  burst,
		bucket: make(map[string]*tokenBucket),
		now:    time.Now,
	}
}

// disabled reports whether the limiter should let every request through.
func (rl *RateLimiter) disabled() bool {
	return rl.rate <= 0 || rl.burst <= 0
}

// allow consumes one token for the given key, returning whether the request is
// permitted and, if not, how long to wait before retrying.
func (rl *RateLimiter) allow(key string) (bool, time.Duration) {
	if rl.disabled() {
		return true, 0
	}
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.now()
	b, ok := rl.bucket[key]
	if !ok {
		rl.bucket[key] = &tokenBucket{tokens: rl.burst - 1, last: now}
		return true, 0
	}

	elapsed := now.Sub(b.last).Seconds()
	b.tokens = minF(rl.burst, b.tokens+elapsed*rl.rate)
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	wait := time.Duration((1-b.tokens)/rl.rate*float64(time.Second)) + time.Millisecond
	return false, wait
}

// Handler is the chi-compatible middleware. On limit it writes a 429 with a
// Retry-After header and the standard error envelope.
func (rl *RateLimiter) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ok, wait := rl.allow(clientKey(r))
		if !ok {
			secs := int(wait.Seconds())
			if secs < 1 {
				secs = 1
			}
			w.Header().Set("Retry-After", itoa(secs))
			WriteError(w, r, http.StatusTooManyRequests, "rate_limited",
				"请求过于频繁，请稍后再试")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func clientKey(r *http.Request) string {
	// RealIP middleware normalises RemoteAddr to the client IP upstream; strip
	// the ephemeral port so all requests from one client share a bucket.
	if r.RemoteAddr == "" {
		return "unknown"
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

// WriteError emits the shared JSON error envelope. Exported so handlers and
// middleware produce identical error shapes.
func WriteError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(errorJSON(code, message, chimw.GetReqID(r.Context())))
}

func minF(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
