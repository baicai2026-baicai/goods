package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

func TestRateLimiterDisabled(t *testing.T) {
	rl := NewRateLimiter(0, 0)
	h := rl.Handler(okHandler())
	for i := 0; i < 100; i++ {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "1.2.3.4"
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("disabled limiter blocked request %d: %d", i, rec.Code)
		}
	}
}

func TestRateLimiterBlocksOverBurst(t *testing.T) {
	rl := NewRateLimiter(1, 3) // burst of 3
	frozen := time.Unix(0, 0)
	rl.now = func() time.Time { return frozen } // freeze time: no refill
	h := rl.Handler(okHandler())

	send := func() int {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "9.9.9.9"
		h.ServeHTTP(rec, req)
		return rec.Code
	}

	for i := 0; i < 3; i++ {
		if code := send(); code != http.StatusOK {
			t.Fatalf("request %d should pass, got %d", i, code)
		}
	}
	if code := send(); code != http.StatusTooManyRequests {
		t.Fatalf("4th request should be 429, got %d", code)
	}
}

func TestRateLimiterRefills(t *testing.T) {
	rl := NewRateLimiter(10, 1) // 1 burst, 10/sec refill
	now := time.Unix(0, 0)
	rl.now = func() time.Time { return now }
	h := rl.Handler(okHandler())

	send := func() (int, string) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "5.5.5.5"
		h.ServeHTTP(rec, req)
		return rec.Code, rec.Header().Get("Retry-After")
	}

	if code, _ := send(); code != http.StatusOK {
		t.Fatalf("first request should pass, got %d", code)
	}
	if code, retry := send(); code != http.StatusTooManyRequests {
		t.Fatalf("second request should be limited, got %d", code)
	} else if retry == "" {
		t.Fatal("expected Retry-After header on 429")
	}

	now = now.Add(200 * time.Millisecond) // refills 2 tokens at 10/sec
	if code, _ := send(); code != http.StatusOK {
		t.Fatalf("request after refill should pass, got %d", code)
	}
}
