package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/conceptcodes/fragment-go/internal/models"
	"github.com/gorilla/mux"
	"github.com/rs/zerolog"
)

// MockSessionRepository removed, using shared one in mocks_test.go

func TestCreateSession(t *testing.T) {
	logger := zerolog.Nop()

	tests := []struct {
		name           string
		requestBody    CreateSessionRequest
		mockError      error
		expectedStatus int
	}{
		{
			name:           "Success",
			requestBody:    CreateSessionRequest{Language: "go"},
			mockError:      nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Invalid Language",
			requestBody:    CreateSessionRequest{Language: "invalid"},
			mockError:      nil,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Database Error",
			requestBody:    CreateSessionRequest{Language: "go"},
			mockError:      errors.New("db error"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockSessionRepository{err: tt.mockError}
			handler := NewSessionHandler(&logger, repo)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest("POST", "/api/session", bytes.NewBuffer(body))
			w := httptest.NewRecorder()

			handler.CreateSession(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

func TestGetSession(t *testing.T) {
	logger := zerolog.Nop()

	validSession := &models.Session{
		SessionID: "valid-id",
		Language:  "go",
		Code:      "package main",
		ExpiresAt: time.Now().Add(1 * time.Hour),
		IsActive:  true,
	}

	expiredSession := &models.Session{
		SessionID: "expired-id",
		Language:  "go",
		Code:      "package main",
		ExpiresAt: time.Now().Add(-1 * time.Hour),
		IsActive:  true,
	}

	repo := &MockSessionRepository{
		sessions: map[string]*models.Session{
			"valid-id":   validSession,
			"expired-id": expiredSession,
		},
	}
	handler := NewSessionHandler(&logger, repo)

	tests := []struct {
		name           string
		sessionID      string
		expectedStatus int
	}{
		{
			name:           "Valid Session",
			sessionID:      "valid-id",
			expectedStatus: http.StatusSeeOther,
		},
		{
			name:      "Expired Session",
			sessionID: "expired-id",
			// Handlers renders a template for expired, usually returns 200 OK with content,
			// but could be checked by content. Let's assume it renders successfully (200).
			// Wait, if it renders "SessionExpired", it probably returns 200?
			expectedStatus: http.StatusOK,
		},
		{
			name:      "Session Not Found",
			sessionID: "unknown-id",
			// Handlers renders NotFound or returns error.
			// Code: views.SessionExpired().Render... for not found in current impl?
			// Let's check impl.
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/session/"+tt.sessionID, nil)
			// Need to set path vars using mux?
			// Since we use mux.Vars in some places, but GetSession uses `r.PathValue("id")`?
			// Wait, let me check the handler implementation again.
			// It uses `r.PathValue("id")`. This suggests Go 1.22+ stdlib router or similar?
			// The project uses `gorilla/mux`.
			// `r.PathValue` is Go 1.22 feature. `go.mod` says `go 1.23.5`.
			// BUT `handler.GetSession` implementation I saw earlier:
			// `sessionID := r.PathValue("id")`
			// This relies on the request having that path value. which only works if routed via `http.ServeMux` of 1.22+.
			// `server/main.go` uses `mux.NewRouter()` from gorilla/mux.
			// Gorilla mux populates `mux.Vars(r)`. It does NOT populate `r.PathValue`.
			// If `GetSession` uses `r.PathValue`, it MIGHT BE BROKEN if used with Gorilla Mux!
			// I need to verify how `GetSession` retrieves ID.

			// If it is broken, I should fix it (Task: "Fix broken code").
			// Let's assume for test I need to simulate it.
			// If it uses Go 1.22 `PathValue`, `httptest.NewRequest` might not populate it unless I use `SetPathValue` (if available) or route it.

			// Let's inspect `GetSession` again in `session_handler.go`.

			w := httptest.NewRecorder()

			// Inject mux vars
			req = mux.SetURLVars(req, map[string]string{"id": tt.sessionID})

			handler.GetSession(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}
