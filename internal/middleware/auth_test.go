package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
)

func TestAdminAuthMiddleware(t *testing.T) {
	logger := zerolog.Nop()
	authMiddleware := NewAdminAuthMiddleware(&logger)

	validToken, err := authMiddleware.CreateSession(1, "admin@test.com")
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	tests := []struct {
		name           string
		cookieValue    string
		expectedStatus int
		shouldRedirect bool
	}{
		{
			name:           "authenticated admin",
			cookieValue:    validToken,
			expectedStatus: http.StatusOK,
			shouldRedirect: false,
		},
		{
			name:           "no cookie",
			cookieValue:    "",
			expectedStatus: http.StatusSeeOther,
			shouldRedirect: true,
		},
		{
			name:           "invalid cookie value",
			cookieValue:    "invalid",
			expectedStatus: http.StatusSeeOther,
			shouldRedirect: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := authMiddleware.RequireAdmin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("OK"))
			}))

			req := httptest.NewRequest("GET", "/admin", nil)
			if tt.cookieValue != "" {
				req.AddCookie(&http.Cookie{
					Name:  "admin_session",
					Value: tt.cookieValue,
				})
			}

			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("got status %d; want %d", w.Code, tt.expectedStatus)
			}

			if tt.shouldRedirect {
				location := w.Header().Get("Location")
				if location != "/admin/login" {
					t.Errorf("got redirect location %s; want /admin/login", location)
				}
			}
		})
	}
}

func TestAdminAuthMiddleware_WithNextHandler(t *testing.T) {
	logger := zerolog.Nop()
	authMiddleware := NewAdminAuthMiddleware(&logger)

	validToken, err := authMiddleware.CreateSession(1, "admin@test.com")
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	called := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	handler := authMiddleware.RequireAdmin(nextHandler)

	req := httptest.NewRequest("GET", "/admin", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if called {
		t.Error("next handler should not be called without authentication")
	}

	called = false
	req = httptest.NewRequest("GET", "/admin", nil)
	req.AddCookie(&http.Cookie{
		Name:  "admin_session",
		Value: validToken,
	})
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if !called {
		t.Error("next handler should be called with valid authentication")
	}
}

func TestAdminAuthMiddleware_SessionExpiry(t *testing.T) {
	logger := zerolog.Nop()
	authMiddleware := NewAdminAuthMiddleware(&logger)

	validToken, err := authMiddleware.CreateSession(1, "admin@test.com")
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	called := false
	handler := authMiddleware.RequireAdmin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/admin", nil)
	req.AddCookie(&http.Cookie{
		Name:  "admin_session",
		Value: validToken,
	})
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if !called {
		t.Error("next handler should be called with valid session")
	}

	authMiddleware.DeleteSession(validToken)

	called = false
	req = httptest.NewRequest("GET", "/admin", nil)
	req.AddCookie(&http.Cookie{
		Name:  "admin_session",
		Value: validToken,
	})
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if called {
		t.Error("next handler should not be called with deleted session")
	}
}
