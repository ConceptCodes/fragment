package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

func TestHealthHandler_HealthHandler(t *testing.T) {
	logger := zerolog.Nop()
	handler := NewHealthHandler(&logger, &gorm.DB{})

	tests := []struct {
		name               string
		method             string
		expectedHTTPStatus int
		expectedStatus     string
	}{
		{
			name:               "GET health returns 200",
			method:             http.MethodGet,
			expectedHTTPStatus: http.StatusOK,
			expectedStatus:     "healthy",
		},
		{
			name:               "POST health returns 405",
			method:             http.MethodPost,
			expectedHTTPStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/health", nil)
			w := httptest.NewRecorder()

			handler.HealthHandler(w, req)

			if w.Code != tt.expectedHTTPStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedHTTPStatus, w.Code)
			}

			if tt.expectedStatus != "" && w.Code == http.StatusOK {
				var response HealthResponse
				if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
					t.Errorf("Failed to unmarshal response: %v", err)
				}

				if response.Status != tt.expectedStatus {
					t.Errorf("Expected status %s, got %s", tt.expectedStatus, response.Status)
				}

				if response.Timestamp == "" {
					t.Error("Expected timestamp in response")
				}
			}
		})
	}
}

func TestHealthHandler_LivenessHandler(t *testing.T) {
	logger := zerolog.Nop()
	handler := NewHealthHandler(&logger, &gorm.DB{})

	tests := []struct {
		name               string
		method             string
		expectedHTTPStatus int
		expectedStatus     string
	}{
		{
			name:               "GET liveness returns 200",
			method:             http.MethodGet,
			expectedHTTPStatus: http.StatusOK,
			expectedStatus:     "alive",
		},
		{
			name:               "POST liveness returns 405",
			method:             http.MethodPost,
			expectedHTTPStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/health/live", nil)
			w := httptest.NewRecorder()

			handler.LivenessHandler(w, req)

			if w.Code != tt.expectedHTTPStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedHTTPStatus, w.Code)
			}

			if tt.expectedStatus != "" && w.Code == http.StatusOK {
				var response HealthStatus
				if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
					t.Errorf("Failed to unmarshal response: %v", err)
				}

				if response.Status != tt.expectedStatus {
					t.Errorf("Expected status %s, got %s", tt.expectedStatus, response.Status)
				}
			}
		})
	}
}

func TestHealthHandler_ReadinessHandler(t *testing.T) {
	logger := zerolog.Nop()

	tests := []struct {
		name               string
		method             string
		expectedHTTPStatus int
		expectedStatus     string
		expectChecks       bool
	}{
		{
			name:               "POST readiness returns 405",
			method:             http.MethodPost,
			expectedHTTPStatus: http.StatusMethodNotAllowed,
			expectChecks:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewHealthHandler(&logger, &gorm.DB{})

			req := httptest.NewRequest(tt.method, "/health/ready", nil)
			w := httptest.NewRecorder()

			handler.ReadinessHandler(w, req)

			if w.Code != tt.expectedHTTPStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedHTTPStatus, w.Code)
			}
		})
	}
}
