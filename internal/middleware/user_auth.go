package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/conceptcodes/fragment-go/internal/models"
	"github.com/conceptcodes/fragment-go/internal/repository"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type UserAuthMiddleware struct {
	log         *zerolog.Logger
	sessionRepo repository.SessionRepository
	db          *gorm.DB
}

func NewUserAuthMiddleware(log *zerolog.Logger, sessionRepo repository.SessionRepository, db *gorm.DB) *UserAuthMiddleware {
	return &UserAuthMiddleware{
		log:         log,
		sessionRepo: sessionRepo,
		db:          db,
	}
}

// User represents an authenticated user
type User struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"` // "user", "admin"
}

// AuthContextKey is the key used to store auth info in context
type AuthContextKey string

const (
	UserContextKey     AuthContextKey = "user"
	SessionContextKey  AuthContextKey = "session"
	IsAuthenticatedKey AuthContextKey = "is_authenticated"
)

// RequireAuth middleware requires authentication for protected routes
func (m *UserAuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := m.getAuthenticatedUser(r)
		if err != nil {
			m.log.Warn().Err(err).Msg("Authentication failed")
			http.Redirect(w, r, "/login?redirect="+r.URL.Path, http.StatusSeeOther)
			return
		}

		// Add user to context
		ctx := context.WithValue(r.Context(), UserContextKey, user)
		ctx = context.WithValue(ctx, IsAuthenticatedKey, true)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// OptionalAuth middleware adds auth info if available, but doesn't require it
func (m *UserAuthMiddleware) OptionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := m.getAuthenticatedUser(r)
		ctx := r.Context()

		if err == nil && user != nil {
			ctx = context.WithValue(ctx, UserContextKey, user)
			ctx = context.WithValue(ctx, IsAuthenticatedKey, true)
		} else {
			ctx = context.WithValue(ctx, IsAuthenticatedKey, false)
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireAdmin middleware requires admin role
func (m *UserAuthMiddleware) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := m.getAuthenticatedUser(r)
		if err != nil || user == nil || user.Role != "admin" {
			m.log.Warn().Msg("Admin access denied")
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		ctx := context.WithValue(r.Context(), UserContextKey, user)
		ctx = context.WithValue(ctx, IsAuthenticatedKey, true)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// SessionAuth middleware validates session access (public or authenticated)
func (m *UserAuthMiddleware) SessionAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract session ID from URL
		sessionID := extractSessionID(r.URL.Path)
		if sessionID == "" {
			next.ServeHTTP(w, r)
			return
		}

		// Get session from repository
		session, err := m.sessionRepo.FindBySessionID(sessionID)
		if err != nil {
			m.log.Warn().Err(err).Str("session_id", sessionID).Msg("Session not found")
			http.Error(w, "Session not found", http.StatusNotFound)
			return
		}

		// Check if session is active and not expired
		if !session.IsActive || time.Now().After(session.ExpiresAt) {
			m.log.Warn().Str("session_id", sessionID).Msg("Session expired or inactive")
			http.Error(w, "Session expired", http.StatusGone)
			return
		}

		// Add session to context
		ctx := context.WithValue(r.Context(), SessionContextKey, session)

		// Check if user is authenticated
		user, err := m.getAuthenticatedUser(r)
		if err == nil && user != nil {
			ctx = context.WithValue(ctx, UserContextKey, user)
			ctx = context.WithValue(ctx, IsAuthenticatedKey, true)

			// Log authenticated access
			m.log.Info().Str("session_id", sessionID).Str("user", user.Username).Msg("Authenticated session access")
		} else {
			ctx = context.WithValue(ctx, IsAuthenticatedKey, false)

			// Log public access
			m.log.Info().Str("session_id", sessionID).Str("ip", r.RemoteAddr).Msg("Public session access")
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (m *UserAuthMiddleware) getAuthenticatedUser(r *http.Request) (*User, error) {
	cookie, err := r.Cookie("user_session")
	if err != nil {
		return nil, err
	}

	if cookie.Value == "" {
		return nil, http.ErrNoCookie
	}

	session, err := m.sessionRepo.FindBySessionID(cookie.Value)
	if err != nil {
		return nil, err
	}

	if !session.IsActive || time.Now().After(session.ExpiresAt) {
		return nil, http.ErrNoCookie
	}

	return &User{
		ID:       session.ID,
		Username: "guest",
		Email:    "",
		Role:     "user",
	}, nil
}

// extractSessionID extracts session ID from URL path
func extractSessionID(path string) string {
	// Path patterns: /session/{id}, /ide/{id}, /ws/{id}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) >= 2 {
		// Check if first part is session-related
		if parts[0] == "session" || parts[0] == "ide" || parts[0] == "ws" {
			return parts[1]
		}
	}
	return ""
}

// GetUserFromContext extracts user from request context
func GetUserFromContext(ctx context.Context) *User {
	if user, ok := ctx.Value(UserContextKey).(*User); ok {
		return user
	}
	return nil
}

// GetSessionFromContext extracts session from request context
func GetSessionFromContext(ctx context.Context) *models.Session {
	if session, ok := ctx.Value(SessionContextKey).(*models.Session); ok {
		return session
	}
	return nil
}

// IsAuthenticated checks if user is authenticated
func IsAuthenticated(ctx context.Context) bool {
	if auth, ok := ctx.Value(IsAuthenticatedKey).(bool); ok {
		return auth
	}
	return false
}
