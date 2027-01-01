package limiter

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLimiter_Burst(t *testing.T) {
	limiter := NewLimiter(10, 1)
	now := time.Now()
	ip := "127.0.0.1"
	limiter.now = func() time.Time { return now }

	for i := range 10 {
		if !limiter.Allow(ip) {
			t.Fatalf("request %d: got false, want true", i+1)
		}
	}
	if limiter.Allow(ip) {
		t.Error("request 11: got true, want false")
	}
}

func TestLimiter_Refill(t *testing.T) {
	limiter := NewLimiter(15, 1)
	now := time.Now()
	ip := "127.0.0.1"
	limiter.now = func() time.Time { return now }

	for i := range 15 {
		if !limiter.Allow(ip) {
			t.Fatalf("initial request %d: got false, want true", i+1)
		}
	}
	if limiter.Allow(ip) {
		t.Fatal("initial request 16: got true, want false")
	}

	now = now.Add(20 * time.Second)

	for i := range 15 {
		if !limiter.Allow(ip) {
			t.Fatalf("refilled request %d: got false, want true", i+1)
		}
	}
	if limiter.Allow(ip) {
		t.Error("refilled request 16: got true, want false")
	}
}
func TestLimiter_IpIsolation(t *testing.T) {
	limiter := NewLimiter(5, 1)
	now := time.Now()
	ip := "127.0.0."
	limiter.now = func() time.Time { return now }
	for i := range 10 {
		for range 5 {
			if !limiter.Allow(ip + strconv.Itoa(i+1)) {
				t.Fatalf("request %d: got false, want true", i+1)
			}
		}
	}
}
func TestLimiter_Concurrent(t *testing.T) {
	limiter := NewLimiter(50, 0)
	now := time.Now()
	limiter.now = func() time.Time { return now }

	var allowed atomic.Int64
	var wg sync.WaitGroup

	for range 200 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if limiter.Allow("127.0.0.1") {
				allowed.Add(1)
			}
		}()
	}

	wg.Wait()

	if got := allowed.Load(); got != 50 {
		t.Errorf("allowed requests: got %d, want 50", got)
	}
}

func TestLimiter_Middleware(t *testing.T) {
	limiter := NewLimiter(2, 1)
	now := time.Now()
	limiter.now = func() time.Time { return now }

	okHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := limiter.Middleware(okHandler)

	for i := range 2 {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		req.RemoteAddr = "127.0.0.1:" + strconv.Itoa(1000+i)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("request %d: got status %d, want %d", i+1, rec.Code, http.StatusOK)
		}
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	req.RemoteAddr = "127.0.0.1:1002"
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("request 3: got status %d, want %d", rec.Code, http.StatusTooManyRequests)
	}
}
