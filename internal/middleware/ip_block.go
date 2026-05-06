package middleware

import (
	"net/http"

	"github.com/conceptcodes/fragment-go/internal/repository"
	"github.com/rs/zerolog"
)

type IPBlockMiddleware struct {
	log           *zerolog.Logger
	blockedIPRepo repository.BlockedIPRepository
}

func NewIPBlockMiddleware(log *zerolog.Logger, blockedIPRepo repository.BlockedIPRepository) *IPBlockMiddleware {
	return &IPBlockMiddleware{
		log:           log,
		blockedIPRepo: blockedIPRepo,
	}
}

func (m *IPBlockMiddleware) CheckIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Use the shared helper that correctly handles IPv6 and proxy headers.
		ip := getClientIP(r)

		blocked, err := m.blockedIPRepo.IsBlocked(ip)
		if err != nil {
			m.log.Error().Err(err).Str("ip", ip).Msg("Failed to check blocked IP")
			// Fail open: log the error but allow the request through.
			next.ServeHTTP(w, r)
			return
		}

		if blocked {
			m.log.Warn().Str("ip", ip).Msg("Blocked request from banned IP")
			http.Error(w, "Access Denied", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}
