package middleware

import (
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/rs/zerolog"
)

type SecurityHeadersMiddleware struct {
	log *zerolog.Logger
}

func NewSecurityHeadersMiddleware(log *zerolog.Logger) *SecurityHeadersMiddleware {
	return &SecurityHeadersMiddleware{
		log: log,
	}
}

func (m *SecurityHeadersMiddleware) Apply(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// HSTS - Force HTTPS (1 year, includeSubDomains, preload)
		w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")

		// X-Frame-Options - Prevent clickjacking
		w.Header().Set("X-Frame-Options", "DENY")

		// X-Content-Type-Options - Prevent MIME type sniffing
		w.Header().Set("X-Content-Type-Options", "nosniff")

		// Referrer-Policy - Control referrer information
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		// Permissions-Policy - Control browser features
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")

		// X-XSS-Protection - Legacy XSS protection (for older browsers)
		w.Header().Set("X-XSS-Protection", "1; mode=block")

		// Content-Security-Policy - Prevent XSS and other injection attacks
		csp := []string{
			"default-src 'self'",
			"script-src 'self' 'unsafe-inline' 'unsafe-eval' 'wasm-unsafe-eval' blob: https://unpkg.com https://cdn.tailwindcss.com https://cdn.jsdelivr.net https://cdnjs.cloudflare.com https://*.hf.co https://*.huggingface.co",
			"style-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net https://cdnjs.cloudflare.com https://fonts.googleapis.com",
			"img-src 'self' data: https:",
			"font-src 'self' https://fonts.gstatic.com https://cdnjs.cloudflare.com",
			"connect-src 'self' ws: wss: https://cdn.jsdelivr.net https://cdn.huggingface.co https://huggingface.co https://cdn-lfs.huggingface.co https://*.hf.co https://*.huggingface.co",
			"worker-src 'self' blob:",
			"child-src 'self' blob:",
			"frame-ancestors 'none'",
			"base-uri 'self'",
			"form-action 'self'",
		}
		w.Header().Set("Content-Security-Policy", joinCSP(csp))

		// Cache-Control for sensitive pages
		if isSensitivePath(r.URL.Path) {
			w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, private")
			w.Header().Set("Pragma", "no-cache")
			w.Header().Set("Expires", "0")
		}

		next.ServeHTTP(w, r)
	})
}

func joinCSP(directives []string) string {
	result := ""
	for i, directive := range directives {
		if i > 0 {
			result += "; "
		}
		result += directive
	}
	return result
}

func isSensitivePath(path string) bool {
	sensitivePaths := []string{
		"/admin",
		"/login",
		"/register",
		"/profile",
		"/settings",
		"/api/",
		"/ws",
	}

	for _, sensitivePath := range sensitivePaths {
		if len(path) >= len(sensitivePath) && path[:len(sensitivePath)] == sensitivePath {
			return true
		}
	}
	return false
}

// CORS middleware for API endpoints
func (m *SecurityHeadersMiddleware) CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			if !isAllowedCORSOrigin(origin) {
				m.log.Warn().Str("origin", origin).Msg("CORS origin rejected")
				if r.Method == http.MethodOptions {
					http.Error(w, "CORS origin not allowed", http.StatusForbidden)
					return
				}
			} else {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			}

		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-CSRF-Token")
		w.Header().Set("Access-Control-Max-Age", strconv.Itoa(86400)) // 24 hours

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func isAllowedCORSOrigin(origin string) bool {
	origin = strings.TrimSpace(strings.ToLower(origin))
	if origin == "" {
		return false
	}

	if origins := os.Getenv("ALLOWED_ORIGINS"); origins != "" {
		for _, allowed := range strings.Split(origins, ",") {
			allowed = strings.TrimSpace(strings.ToLower(allowed))
			if allowed != "" && origin == allowed {
				return true
			}
		}
		return false
	}

	env := strings.ToLower(os.Getenv("ENV"))
	if env == "development" || env == "dev" || env == "local" {
		return strings.HasPrefix(origin, "http://localhost:") ||
			strings.HasPrefix(origin, "http://127.0.0.1:")
	}

	if domain := strings.TrimSpace(strings.ToLower(os.Getenv("RAILWAY_PUBLIC_DOMAIN"))); domain != "" {
		return origin == "https://"+domain
	}

	return false
}
