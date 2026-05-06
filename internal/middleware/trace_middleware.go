package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

// loggerKey is an unexported context key for the per-request logger.
type loggerKey struct{}

// LoggerFromContext retrieves the per-request logger injected by TraceRequestMiddleware.
// Falls back to the provided default if not present.
func LoggerFromContext(ctx context.Context, fallback *zerolog.Logger) *zerolog.Logger {
	if l, ok := ctx.Value(loggerKey{}).(*zerolog.Logger); ok && l != nil {
		return l
	}
	return fallback
}

type TraceRequestMiddleware struct {
	log *zerolog.Logger
}

func NewTraceRequestMiddleware(log *zerolog.Logger) *TraceRequestMiddleware {
	return &TraceRequestMiddleware{
		log: log,
	}
}

func generateTraceID() string {
	return uuid.New().String()
}

func (m *TraceRequestMiddleware) Start(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID := r.Header.Get("X-Trace-ID")
		if traceID == "" {
			traceID = generateTraceID()
			r.Header.Set("X-Trace-ID", traceID)
		}

		// Build a request-scoped logger without mutating the shared m.log field.
		sublog := m.log.With().
			Str("trace_id", traceID).
			Str("method", r.Method).
			Str("url", r.URL.String()).
			Str("remote_addr", r.RemoteAddr).
			Str("user_agent", r.UserAgent()).
			Logger()

		sublog.Info().Msg("Request received")

		// Store the scoped logger in the context so downstream handlers can use it.
		ctx := context.WithValue(r.Context(), loggerKey{}, &sublog)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
