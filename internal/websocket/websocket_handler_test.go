package websocket

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/conceptcodes/fragment-go/internal/models"
)

type MockSessionRepository struct {
	mock.Mock
}

func (m *MockSessionRepository) Create(user *models.Session) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockSessionRepository) Count() (int64, error) {
	args := m.Called()
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockSessionRepository) FindByID(id string) (*models.Session, error) {
	args := m.Called(id)
	return args.Get(0).(*models.Session), args.Error(1)
}

func (m *MockSessionRepository) FindBySessionID(sessionID string) (*models.Session, error) {
	args := m.Called(sessionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Session), args.Error(1)
}

func (m *MockSessionRepository) CountByIpAddress() (int64, error) {
	args := m.Called()
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockSessionRepository) GetAll() ([]models.Session, error) {
	args := m.Called()
	return args.Get(0).([]models.Session), args.Error(1)
}

func (m *MockSessionRepository) DeleteByIP(ip string) error {
	args := m.Called(ip)
	return args.Error(0)
}

func setupTestHandler() (*WebSocketHandler, *MockSessionRepository) {
	mockRepo := &MockSessionRepository{}
	logger := zerolog.New(zerolog.NewConsoleWriter())
	handler := NewWebSocketHandler(&logger, nil, nil, mockRepo)
	return handler, mockRepo
}

func TestHandleWebSocket_MissingSessionID(t *testing.T) {
	handler, _ := setupTestHandler()

	req := httptest.NewRequest("GET", "/ws", nil)
	w := httptest.NewRecorder()

	handler.HandleWebSocket(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Session ID required")
}

func TestHandleWebSocket_InvalidSessionID(t *testing.T) {
	handler, mockRepo := setupTestHandler()

	mockRepo.On("FindBySessionID", "invalid-session-123").Return(nil, errors.New("session not found"))

	req := httptest.NewRequest("GET", "/ws/invalid-session-123", nil)
	w := httptest.NewRecorder()

	req = mux.SetURLVars(req, map[string]string{"id": "invalid-session-123"})

	handler.HandleWebSocket(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "Session not found")
	mockRepo.AssertExpectations(t)
}

func TestHandleWebSocket_ExpiredSession(t *testing.T) {
	handler, mockRepo := setupTestHandler()

	expiredSession := &models.Session{
		SessionID: "expired-session-456",
		ExpiresAt: time.Now().Add(-1 * time.Hour),
		IsActive:  true,
	}

	mockRepo.On("FindBySessionID", "expired-session-456").Return(expiredSession, nil)

	req := httptest.NewRequest("GET", "/ws/expired-session-456", nil)
	w := httptest.NewRecorder()

	req = mux.SetURLVars(req, map[string]string{"id": "expired-session-456"})

	handler.HandleWebSocket(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "Session expired or inactive")
	mockRepo.AssertExpectations(t)
}

func TestHandleWebSocket_InactiveSession(t *testing.T) {
	handler, mockRepo := setupTestHandler()

	inactiveSession := &models.Session{
		SessionID: "inactive-session-789",
		ExpiresAt: time.Now().Add(1 * time.Hour),
		IsActive:  false,
	}

	mockRepo.On("FindBySessionID", "inactive-session-789").Return(inactiveSession, nil)

	req := httptest.NewRequest("GET", "/ws/inactive-session-789", nil)
	w := httptest.NewRecorder()

	req = mux.SetURLVars(req, map[string]string{"id": "inactive-session-789"})

	handler.HandleWebSocket(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "Session expired or inactive")
	mockRepo.AssertExpectations(t)
}

func TestHandleWebSocket_ValidSessionFromURLParam(t *testing.T) {
	handler, mockRepo := setupTestHandler()

	validSession := &models.Session{
		SessionID: "valid-session-101",
		ExpiresAt: time.Now().Add(1 * time.Hour),
		IsActive:  true,
	}

	mockRepo.On("FindBySessionID", "valid-session-101").Return(validSession, nil)

	req := httptest.NewRequest("GET", "/ws?session_id=valid-session-101", nil)
	w := httptest.NewRecorder()

	handler.HandleWebSocket(w, req)

	// Session validation passes (no 401), but WebSocket upgrade fails with 400 due to missing headers
	assert.NotEqual(t, http.StatusUnauthorized, w.Code)
	mockRepo.AssertExpectations(t)
}

func TestHandleWebSocket_ValidSessionFromPath(t *testing.T) {
	handler, mockRepo := setupTestHandler()

	validSession := &models.Session{
		SessionID: "valid-session-202",
		ExpiresAt: time.Now().Add(1 * time.Hour),
		IsActive:  true,
	}

	mockRepo.On("FindBySessionID", "valid-session-202").Return(validSession, nil)

	req := httptest.NewRequest("GET", "/ws/valid-session-202", nil)
	w := httptest.NewRecorder()

	req = mux.SetURLVars(req, map[string]string{"id": "valid-session-202"})

	handler.HandleWebSocket(w, req)

	assert.NotEqual(t, http.StatusUnauthorized, w.Code)
	mockRepo.AssertExpectations(t)
}

func TestHandleWebSocket_ValidSessionWithWebSocketHeaders(t *testing.T) {
	handler, mockRepo := setupTestHandler()

	validSession := &models.Session{
		SessionID: "valid-session-303",
		ExpiresAt: time.Now().Add(1 * time.Hour),
		IsActive:  true,
	}

	mockRepo.On("FindBySessionID", "valid-session-303").Return(validSession, nil)

	req := httptest.NewRequest("GET", "/ws/valid-session-303", nil)
	req.Header.Set("Connection", "upgrade")
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Sec-WebSocket-Version", "13")
	req.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")

	w := httptest.NewRecorder()

	req = mux.SetURLVars(req, map[string]string{"id": "valid-session-303"})

	handler.HandleWebSocket(w, req)

	assert.NotEqual(t, http.StatusBadRequest, w.Code)
	assert.NotEqual(t, http.StatusUnauthorized, w.Code)
	mockRepo.AssertExpectations(t)
}
