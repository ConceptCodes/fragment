package websocket

import (
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
)

func TestNormalizeHost(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Host with port",
			input:    "localhost:8080",
			expected: "localhost",
		},
		{
			name:     "Origin URL",
			input:    "https://app.example.com:443",
			expected: "app.example.com",
		},
		{
			name:     "Plain hostname",
			input:    "example.com",
			expected: "example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := normalizeHost(tt.input)
			if result != tt.expected {
				t.Fatalf("normalizeHost(%q) = %q, expected %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestCheckOrigin_AllowsSameHostDifferentPort(t *testing.T) {
	logger := zerolog.Nop()
	handler := &WebSocketHandler{log: &logger}

	req := httptest.NewRequest("GET", "http://localhost:8080/ws", nil)
	req.Host = "localhost:8080"
	req.Header.Set("Origin", "http://localhost:3000")

	if !handler.checkOrigin(req) {
		t.Fatal("expected same-host origin to be allowed")
	}
}

func TestCheckOrigin_RejectsUnknownOrigin(t *testing.T) {
	t.Setenv("ALLOWED_ORIGINS", "")

	logger := zerolog.Nop()
	handler := &WebSocketHandler{log: &logger}

	req := httptest.NewRequest("GET", "http://localhost:8080/ws", nil)
	req.Host = "localhost:8080"
	req.Header.Set("Origin", "https://malicious.example.net")

	if handler.checkOrigin(req) {
		t.Fatal("expected unknown origin to be rejected")
	}
}

func TestCheckOrigin_UsesAllowlist(t *testing.T) {
	t.Setenv("ALLOWED_ORIGINS", "https://app.example.com,internal.example.com")

	logger := zerolog.Nop()
	handler := &WebSocketHandler{log: &logger}

	req := httptest.NewRequest("GET", "http://service.example.com/ws", nil)
	req.Host = "service.example.com"
	req.Header.Set("Origin", "https://sub.internal.example.com")

	if !handler.checkOrigin(req) {
		t.Fatal("expected allowlisted origin suffix to be allowed")
	}
}
