package middleware

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

type AdminSession struct {
	UserID    uint
	Email     string
	CreatedAt time.Time
	ExpiresAt time.Time
}

type AdminAuthMiddleware struct {
	log        *zerolog.Logger
	signingKey []byte
	revoked    sync.Map
}

func NewAdminAuthMiddleware(log *zerolog.Logger) *AdminAuthMiddleware {
	signingKey := []byte(os.Getenv("ADMIN_SESSION_SECRET"))
	if len(signingKey) == 0 {
		if strings.EqualFold(os.Getenv("ENV"), "production") {
			log.Fatal().Msg("ADMIN_SESSION_SECRET is required when ENV=production")
		}
		fallback, err := generateTokenBytes(32)
		if err != nil {
			fallback = []byte("fragment-admin-session-fallback")
		}
		signingKey = fallback
		log.Warn().Msg("ADMIN_SESSION_SECRET is not set; using ephemeral in-process signing key")
	}

	m := &AdminAuthMiddleware{
		log:        log,
		signingKey: signingKey,
	}
	go m.cleanupRevocations()
	return m
}

func (m *AdminAuthMiddleware) CreateSession(userID uint, email string) (string, error) {
	session := &AdminSession{
		UserID:    userID,
		Email:     email,
		CreatedAt: time.Now().UTC(),
		ExpiresAt: time.Now().UTC().Add(24 * time.Hour),
	}

	payloadJSON, err := json.Marshal(session)
	if err != nil {
		return "", err
	}

	payload := base64.RawURLEncoding.EncodeToString(payloadJSON)
	signature := m.sign(payload)
	return payload + "." + signature, nil
}

func (m *AdminAuthMiddleware) ValidateSession(token string) (*AdminSession, bool) {
	if token == "" {
		return nil, false
	}

	if m.isRevoked(token) {
		return nil, false
	}

	payload, signature, err := splitToken(token)
	if err != nil {
		return nil, false
	}

	if !hmac.Equal([]byte(signature), []byte(m.sign(payload))) {
		return nil, false
	}

	payloadJSON, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return nil, false
	}

	var session AdminSession
	if err := json.Unmarshal(payloadJSON, &session); err != nil {
		return nil, false
	}

	if time.Now().After(session.ExpiresAt) {
		return nil, false
	}

	if session.Email == "" || session.UserID == 0 {
		return nil, false
	}

	return &session, true
}

func (m *AdminAuthMiddleware) DeleteSession(token string) {
	if token == "" {
		return
	}

	if session, valid := m.ValidateSession(token); valid {
		m.revoked.Store(token, session.ExpiresAt)
		return
	}

	m.revoked.Store(token, time.Now().UTC().Add(24*time.Hour))
}

func (m *AdminAuthMiddleware) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("admin_session")
		if err != nil {
			http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
			return
		}

		session, valid := m.ValidateSession(cookie.Value)
		if !valid {
			http.SetCookie(w, &http.Cookie{
				Name:     "admin_session",
				Value:    "",
				Path:     "/",
				MaxAge:   -1,
				HttpOnly: true,
				Secure:   true,
				SameSite: http.SameSiteStrictMode,
			})
			http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
			return
		}

		m.log.Debug().
			Str("email", session.Email).
			Msg("Admin authenticated")
		next.ServeHTTP(w, r)
	})
}

func (m *AdminAuthMiddleware) cleanupRevocations() {
	ticker := time.NewTicker(1 * time.Hour)
	for range ticker.C {
		m.revoked.Range(func(key, value interface{}) bool {
			expiry, ok := value.(time.Time)
			if !ok || time.Now().After(expiry) {
				m.revoked.Delete(key)
			}
			return true
		})
	}
}

func generateTokenBytes(length int) ([]byte, error) {
	if length <= 0 {
		return nil, errors.New("invalid token length")
	}
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return nil, err
	}
	return bytes, nil
}

func (m *AdminAuthMiddleware) sign(payload string) string {
	mac := hmac.New(sha256.New, m.signingKey)
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func splitToken(token string) (payload string, signature string, err error) {
	payload, signature, found := strings.Cut(token, ".")
	if !found || payload == "" || signature == "" {
		return "", "", errors.New("invalid token")
	}
	return payload, signature, nil
}

func (m *AdminAuthMiddleware) isRevoked(token string) bool {
	value, ok := m.revoked.Load(token)
	if !ok {
		return false
	}

	expiry, ok := value.(time.Time)
	if !ok || time.Now().After(expiry) {
		m.revoked.Delete(token)
		return false
	}

	return true
}
