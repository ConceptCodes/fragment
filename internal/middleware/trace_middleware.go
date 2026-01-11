package middleware

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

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

		sublog := m.log.With().Str("trace_id", traceID).
			Str("method", r.Method).
			Str("url", r.URL.String()).
			Str("remote_addr", r.RemoteAddr).
			Str("user_agent", r.UserAgent()).
			Logger()

		m.log = &sublog
		m.log.Info().Msg("Request received")
		r = r.WithContext(r.Context())

		next.ServeHTTP(w, r)
	})
}
