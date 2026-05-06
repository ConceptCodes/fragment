package middleware

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/rs/zerolog"
)

type CSRFMiddleware struct {
	log          *zerolog.Logger
	cookieName   string
	headerName   string
	formField    string
	cookieSecure bool
	cookiePath   string
}

func NewCSRFMiddleware(log *zerolog.Logger) *CSRFMiddleware {
	env := strings.ToLower(os.Getenv("ENV"))
	if env == "" {
		env = strings.ToLower(os.Getenv("ENVIRONMENT"))
	}

	cookieSecure := true
	if env == "development" || env == "dev" || env == "local" {
		cookieSecure = false
	}

	return &CSRFMiddleware{
		log:          log,
		cookieName:   "csrf_token",
		headerName:   "X-CSRF-Token",
		formField:    "csrf_token",
		cookieSecure: cookieSecure,
		cookiePath:   "/",
	}
}

func (m *CSRFMiddleware) Protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip CSRF check for safe methods
		if isSafeMethod(r.Method) {
			next.ServeHTTP(w, r)
			return
		}

		// Get CSRF token from cookie
		var csrfToken string
		cookie, err := r.Cookie(m.cookieName)
		if err == nil {
			csrfToken = cookie.Value
		}

		// Get CSRF token from request (header or form)
		var requestToken string
		if token := r.Header.Get(m.headerName); token != "" {
			requestToken = token
		} else if token := r.FormValue(m.formField); token != "" {
			requestToken = token
		}

		// Validate CSRF token
		if csrfToken == "" || requestToken == "" || !validateTokens(csrfToken, requestToken) {
			m.log.Warn().Str("ip", r.RemoteAddr).Str("path", r.URL.Path).Msg("CSRF validation failed")
			http.Error(w, "Invalid CSRF Token", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (m *CSRFMiddleware) AddToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check if token already exists
		var existingToken string
		cookie, err := r.Cookie(m.cookieName)
		if err == nil {
			existingToken = cookie.Value
		}

		// Generate new token if needed
		if existingToken == "" {
			existingToken = generateToken()
			secureCookie := m.cookieSecure || r.TLS != nil
			http.SetCookie(w, &http.Cookie{
				Name:     m.cookieName,
				Value:    existingToken,
				Path:     m.cookiePath,
				Secure:   secureCookie,
				HttpOnly: false,
				SameSite: http.SameSiteStrictMode,
				MaxAge:   86400, // 24 hours
			})
		}

		next.ServeHTTP(w, r)
	})
}

func isSafeMethod(method string) bool {
	safeMethods := []string{"GET", "HEAD", "OPTIONS", "TRACE"}
	for _, m := range safeMethods {
		if strings.EqualFold(method, m) {
			return true
		}
	}
	return false
}

func generateToken() string {
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		// Fallback to timestamp-based token if crypto fails
		return fmt.Sprintf("%x", token)
	}
	return base64.URLEncoding.EncodeToString(token)
}

func validateTokens(cookieToken, requestToken string) bool {
	// Use constant-time comparison to prevent timing attacks
	return subtle.ConstantTimeCompare([]byte(cookieToken), []byte(requestToken)) == 1
}

// CSRFExemptMiddleware skips CSRF protection for specific paths
type CSRFExemptMiddleware struct {
	csrfMiddleware *CSRFMiddleware
	exemptPaths    []string
	log            *zerolog.Logger
}

func NewCSRFExemptMiddleware(log *zerolog.Logger, exemptPaths []string) *CSRFExemptMiddleware {
	return &CSRFExemptMiddleware{
		csrfMiddleware: NewCSRFMiddleware(log),
		exemptPaths:    exemptPaths,
		log:            log,
	}
}

func (m *CSRFExemptMiddleware) Protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check if path is exempt
		for _, exemptPath := range m.exemptPaths {
			if strings.HasPrefix(r.URL.Path, exemptPath) {
				next.ServeHTTP(w, r)
				return
			}
		}

		// Apply CSRF protection
		m.csrfMiddleware.Protect(next).ServeHTTP(w, r)
	})
}

func (m *CSRFExemptMiddleware) AddToken(next http.Handler) http.Handler {
	return m.csrfMiddleware.AddToken(next)
}
