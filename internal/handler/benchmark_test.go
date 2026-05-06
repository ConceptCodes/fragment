package handlers

import (
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
)

func BenchmarkGetStarterCode(b *testing.B) {
	languages := []string{"go", "typescript", "javascript", "python", "invalid"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, lang := range languages {
			_ = getStarterCode(lang)
		}
	}
}

func BenchmarkCreateSessionHandler(b *testing.B) {
	logger := zerolog.Nop()
	repo := &MockSessionRepository{}
	handler := NewSessionHandler(&logger, repo)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("POST", "/api/session", nil)
		w := httptest.NewRecorder()
		handler.CreateSession(w, req)
	}
}

func BenchmarkSessionHandlerParallel(b *testing.B) {
	logger := zerolog.Nop()
	repo := &MockSessionRepository{}

	b.RunParallel(func(pb *testing.PB) {
		handler := NewSessionHandler(&logger, repo)
		for pb.Next() {
			req := httptest.NewRequest("POST", "/api/session", nil)
			w := httptest.NewRecorder()
			handler.CreateSession(w, req)
		}
	})
}

func BenchmarkLanguageValidation(b *testing.B) {
	validLanguages := map[string]bool{
		"go":         true,
		"typescript": true,
		"javascript": true,
		"python":     true,
	}

	testLanguages := []string{"go", "typescript", "javascript", "python", "java", "ruby", "rust", "c++", "invalid"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, lang := range testLanguages {
			_ = validLanguages[lang]
		}
	}
}

func BenchmarkSessionIDGeneration(b *testing.B) {
	b.Run("uuid", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = generateSessionID()
		}
	})
}

// Helper function for benchmarking
func generateSessionID() string {
	// Simple mock for benchmarking
	return "session-12345"
}
