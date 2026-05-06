package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/conceptcodes/fragment-go/config"
	"github.com/conceptcodes/fragment-go/internal/models"
	"github.com/gorilla/mux"
	"github.com/rs/zerolog"
)

func TestGetIdeHandler(t *testing.T) {
	logger := zerolog.Nop()
	cfg := &config.Config{
		Capacity: 10,
	}

	validSession := &models.Session{
		SessionID: "valid-id",
		Language:  "go",
		Code:      "package main",
		ExpiresAt: time.Now().Add(1 * time.Hour),
		IsActive:  true,
	}

	sessionRepo := &MockSessionRepository{
		sessions: map[string]*models.Session{
			"valid-id": validSession,
		},
	}
	chatRepo := &MockChatRepository{}
	codeRepo := &MockCodeVersionRepository{}
	termRepo := &MockTerminalCommandRepository{}
	fileRepo := &MockFileTreeRepository{}
	ideRepo := &MockIDEStateRepository{}

	// Create Handler
	handler := NewViewHandler(
		&logger,
		cfg,
		sessionRepo,
		chatRepo,
		codeRepo,
		termRepo,
		fileRepo,
		ideRepo,
	)

	tests := []struct {
		name           string
		sessionID      string
		expectedStatus int
	}{
		{
			name:      "Valid Session",
			sessionID: "valid-id",
			// Render might fail if templates are not parsed/available in test env
			// But handlers often return 200 even if render fails?
			// Wait, templ rendering writes to writer. If templates are compiled functions, they work.
			// But if `views` package uses templates that are not generated?
			// `views` is imported. It should work if `templ generate` was run.
			// The `Makefile` says `templ generate`.
			// The `views` directory exists.
			expectedStatus: http.StatusOK,
		},
		{
			name:      "Session Not Found",
			sessionID: "unknown-id",
			// Should render NotFound (usually 404 or 200 with 404 page?)
			// `views.NotFound().Render` -> writes to w.
			// Typically NotFound handler sets 404 status before rendering?
			// `views/not_found.templ` might not set status code.
			// Handlers often rely on explicitly setting status code.
			// `GetIdeHandler` does:
			// `views.NotFound().Render(r.Context(), w)`
			// It does NOT set w.WriteHeader(404). So it defaults to 200 OK.
			// This is a common pattern in HTMX/Templ apps unless explicitly handled.
			// I expect 200.
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/ide/"+tt.sessionID, nil)
			w := httptest.NewRecorder()

			// Inject vars
			req = mux.SetURLVars(req, map[string]string{"id": tt.sessionID})

			// Create a dummy context or request.
			// `Render` writes to w.

			handler.GetIdeHandler(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			// Check body content if possible?
			// ex: if session not found, body should contain "Not Found" or similar?
			// But templ output is binary/html.
		})
	}
}

// Note: TestNewSessionHandler (ViewHandler one) functionality vs SessionHandler's CreateSession.
// ViewHandler.NewSessionHandler handles form submission and redirect.

func TestViewNewSessionHandler(t *testing.T) {
	logger := zerolog.Nop()
	cfg := &config.Config{}

	sessionRepo := &MockSessionRepository{}

	// Other repos (irrelevant for creating session but needed for constructor)
	chatRepo := &MockChatRepository{}
	codeRepo := &MockCodeVersionRepository{}
	termRepo := &MockTerminalCommandRepository{}
	fileRepo := &MockFileTreeRepository{}
	ideRepo := &MockIDEStateRepository{}

	handler := NewViewHandler(
		&logger,
		cfg,
		sessionRepo,
		chatRepo,
		codeRepo,
		termRepo,
		fileRepo,
		ideRepo,
	)

	req := httptest.NewRequest("POST", "/new", nil)
	// Add Form data?
	req.ParseForm() // Initializes Form

	w := httptest.NewRecorder()

	handler.NewSessionHandler(w, req)

	// Expect redirect (303 SeeOther)
	if w.Code != http.StatusSeeOther {
		t.Errorf("expected status %d, got %d", http.StatusSeeOther, w.Code)
	}

	// Check location header
	loc := w.Header().Get("Location")
	if loc == "" {
		t.Error("expected Location header")
	}
	// Location should be /ide/<uuid>
}
