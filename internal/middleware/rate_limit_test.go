package middleware

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

func TestRateLimiter_Allow(t *testing.T) {
	logger := zerolog.Nop()

	tests := []struct {
		name       string
		limit      int
		requests   int
		expectLast bool
	}{
		{
			name:       "single request allowed",
			limit:      3,
			requests:   1,
			expectLast: true,
		},
		{
			name:       "limit allows exact number",
			limit:      3,
			requests:   3,
			expectLast: true, // 3rd request should be allowed with limit of 3
		},
		{
			name:       "exceeds limit blocks extra",
			limit:      3,
			requests:   4,
			expectLast: false, // 4th request should be blocked
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rl := NewRateLimiter(&logger, tt.limit, 100*time.Millisecond)
			ip := "192.168.1.1"

			var lastAllowed bool
			for i := 0; i < tt.requests; i++ {
				lastAllowed = rl.allow(ip)
			}

			if lastAllowed != tt.expectLast {
				t.Errorf("last request: got allowed=%v; want %v", lastAllowed, tt.expectLast)
			}
		})
	}
}

func TestRateLimiter_ConcurrentAccess(t *testing.T) {
	logger := zerolog.Nop()
	rl := NewRateLimiter(&logger, 100, time.Second)

	var wg sync.WaitGroup
	successCount := 0
	var mu sync.Mutex

	// Make concurrent requests from same IP
	for i := 0; i < 150; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if rl.allow("192.168.1.1") {
				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	// Should allow exactly 100 requests
	if successCount != 100 {
		t.Errorf("got %d successful requests; want 100", successCount)
	}
}

func TestRateLimiter_BlockIP(t *testing.T) {
	logger := zerolog.Nop()
	rl := NewRateLimiter(&logger, 2, time.Second)

	handler := rl.Limit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	ip := "192.168.1.1:12345"

	// First request should succeed
	req1 := httptest.NewRequest("GET", "/", nil)
	req1.RemoteAddr = ip
	w1 := httptest.NewRecorder()
	handler.ServeHTTP(w1, req1)
	if w1.Code != http.StatusOK {
		t.Error("first request should succeed")
	}

	// Second request should succeed
	req2 := httptest.NewRequest("GET", "/", nil)
	req2.RemoteAddr = ip
	w2 := httptest.NewRecorder()
	handler.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Error("second request should succeed")
	}

	// Third request should be blocked (exceeds limit)
	req3 := httptest.NewRequest("GET", "/", nil)
	req3.RemoteAddr = ip
	w3 := httptest.NewRecorder()
	handler.ServeHTTP(w3, req3)
	if w3.Code != http.StatusTooManyRequests {
		t.Error("third request should be blocked (exceeds limit)")
	}

	// Now IP should be blocked for subsequent requests
	req4 := httptest.NewRequest("GET", "/", nil)
	req4.RemoteAddr = ip
	w4 := httptest.NewRecorder()
	handler.ServeHTTP(w4, req4)
	if w4.Code != http.StatusTooManyRequests {
		t.Error("IP should remain blocked for subsequent requests")
	}
}

func TestRateLimiter_LimitHandler(t *testing.T) {
	logger := zerolog.Nop()
	rl := NewRateLimiter(&logger, 2, time.Second)

	handler := rl.Limit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}))

	tests := []struct {
		name           string
		requests       int
		expectedStatus []int
	}{
		{
			name:     "within limit",
			requests: 2,
			expectedStatus: []int{
				http.StatusOK,
				http.StatusOK,
			},
		},
		{
			name:     "exceeds limit",
			requests: 3,
			expectedStatus: []int{
				http.StatusOK,
				http.StatusOK,
				http.StatusTooManyRequests,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use different IP for each test to avoid interference
			ip := "192.168.1.100:12345"
			if tt.name == "exceeds limit" {
				ip = "192.168.1.200:12345"
			}

			for i := 0; i < tt.requests; i++ {
				req := httptest.NewRequest("GET", "/", nil)
				req.RemoteAddr = ip
				w := httptest.NewRecorder()

				handler.ServeHTTP(w, req)

				expected := tt.expectedStatus[i]
				if w.Code != expected {
					t.Errorf("request %d: got status %d; want %d", i+1, w.Code, expected)
				}
			}
		})
	}
}

func TestRateLimiter_ClientIPDetection(t *testing.T) {
	logger := zerolog.Nop()

	tests := []struct {
		name       string
		remoteAddr string
		headers    map[string]string
		expectedIP string
	}{
		{
			name:       "x-forwarded-for header",
			remoteAddr: "10.0.0.1:12345",
			headers: map[string]string{
				"X-Forwarded-For": "203.0.113.195",
			},
			expectedIP: "203.0.113.195",
		},
		{
			name:       "x-forwarded-for chain",
			remoteAddr: "10.0.0.1:12345",
			headers: map[string]string{
				"X-Forwarded-For": "203.0.113.195, 10.0.0.2, 10.0.0.3",
			},
			expectedIP: "203.0.113.195",
		},
		{
			name:       "x-real-ip header",
			remoteAddr: "10.0.0.1:12345",
			headers: map[string]string{
				"X-Real-IP": "198.51.100.1",
			},
			expectedIP: "198.51.100.1",
		},
		{
			name:       "no headers",
			remoteAddr: "192.168.1.100:54321",
			headers:    map[string]string{},
			expectedIP: "192.168.1.100",
		},
		{
			name:       "x-forwarded-for takes precedence",
			remoteAddr: "10.0.0.1:12345",
			headers: map[string]string{
				"X-Forwarded-For": "203.0.113.195",
				"X-Real-IP":       "198.51.100.1",
			},
			expectedIP: "203.0.113.195",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rl := NewRateLimiter(&logger, 2, time.Second)
			handler := rl.Limit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))

			req := httptest.NewRequest("GET", "/", nil)
			req.RemoteAddr = tt.remoteAddr
			for key, value := range tt.headers {
				req.Header.Set(key, value)
			}

			if got := getClientIP(req); got != tt.expectedIP {
				t.Fatalf("getClientIP() = %q; want %q", got, tt.expectedIP)
			}

			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)

			// The handler should process without error
			if w.Code != http.StatusOK {
				t.Errorf("got status %d; want %d", w.Code, http.StatusOK)
			}
		})
	}
}

func TestRateLimiter_WindowExpiration(t *testing.T) {
	logger := zerolog.Nop()
	rl := NewRateLimiter(&logger, 2, 100*time.Millisecond)

	ip := "192.168.1.1"

	// Make 2 requests (at limit)
	if !rl.allow(ip) {
		t.Error("first request should be allowed")
	}
	if !rl.allow(ip) {
		t.Error("second request should be allowed")
	}

	// Third should be blocked
	if rl.allow(ip) {
		t.Error("third request should be blocked (at limit)")
	}

	// Wait for window to expire
	time.Sleep(150 * time.Millisecond)

	// Should be allowed again after window expires
	if !rl.allow(ip) {
		t.Error("request should be allowed after window expires")
	}
}

func TestPerPathRateLimiter(t *testing.T) {
	logger := zerolog.Nop()

	tests := []struct {
		name           string
		path           string
		requests       int
		expectedDenied int
	}{
		{
			name:           "global limit - normal path",
			path:           "/some/path",
			requests:       101,
			expectedDenied: 1, // 101st request should be denied
		},
		{
			name:           "admin login limit",
			path:           "/admin/login",
			requests:       6,
			expectedDenied: 1, // 6th request should be denied
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pprl := NewPerPathRateLimiter(&logger, nil)
			handler := pprl.Limit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("OK"))
			}))

			// Use same IP for all requests in this test
			ip := "192.168.1.1:12345"
			deniedCount := 0

			for i := 0; i < tt.requests; i++ {
				req := httptest.NewRequest("GET", tt.path, nil)
				req.RemoteAddr = ip
				w := httptest.NewRecorder()

				handler.ServeHTTP(w, req)

				if w.Code == http.StatusTooManyRequests {
					deniedCount++
				}
			}

			if deniedCount != tt.expectedDenied {
				t.Errorf("got %d denied requests; want %d", deniedCount, tt.expectedDenied)
			}
		})
	}
}

func TestRateLimiter_Cleanup(t *testing.T) {
	logger := zerolog.Nop()
	rl := NewRateLimiter(&logger, 100, 50*time.Millisecond)

	ip := "192.168.1.1"

	// Make a request
	if !rl.allow(ip) {
		t.Error("request should be allowed")
	}

	// Wait longer than window
	time.Sleep(100 * time.Millisecond)

	// Make another request - old one should be cleaned up
	if !rl.allow(ip) {
		t.Error("request should be allowed after cleanup")
	}

	// Should still have only 1 active request (not 2)
	// We can't directly check internal state, but we can verify
	// that we haven't hit the limit
	for i := 0; i < 99; i++ {
		if !rl.allow(ip) {
			t.Errorf("request %d should be allowed (cleanup should have occurred)", i+2)
		}
	}

	// 101st request should be blocked
	if rl.allow(ip) {
		t.Error("101st request should be blocked")
	}
}
