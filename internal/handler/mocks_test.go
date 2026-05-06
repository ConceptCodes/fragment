package handlers

import (
	"errors"

	"github.com/conceptcodes/fragment-go/internal/models"
)

// MockSessionRepository
type MockSessionRepository struct {
	sessions map[string]*models.Session
	err      error
}

func (m *MockSessionRepository) Create(session *models.Session) error {
	if m.err != nil {
		return m.err
	}
	if m.sessions == nil {
		m.sessions = make(map[string]*models.Session)
	}
	m.sessions[session.SessionID] = session
	return nil
}

func (m *MockSessionRepository) Count() (int64, error) {
	return int64(len(m.sessions)), m.err
}

func (m *MockSessionRepository) FindByID(id string) (*models.Session, error) {
	return nil, nil
}

func (m *MockSessionRepository) FindBySessionID(sessionID string) (*models.Session, error) {
	if m.err != nil {
		return nil, m.err
	}
	if session, ok := m.sessions[sessionID]; ok {
		return session, nil
	}
	return nil, errors.New("session not found")
}

func (m *MockSessionRepository) CountByIpAddress() (int64, error) {
	return 0, nil
}

func (m *MockSessionRepository) GetAll() ([]models.Session, error) {
	if m.err != nil {
		return nil, m.err
	}
	var sessions []models.Session
	for _, s := range m.sessions {
		sessions = append(sessions, *s)
	}
	return sessions, nil
}

func (m *MockSessionRepository) DeleteByIP(ip string) error {
	return m.err
}

// MockChatRepository
type MockChatRepository struct {
	messages map[string][]models.ChatMessage
	err      error
}

func (m *MockChatRepository) GetHistory(sessionID string) ([]models.ChatMessage, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.messages[sessionID], nil
}

func (m *MockChatRepository) SaveMessage(message *models.ChatMessage) error {
	return m.err
}

// Other Mocks (Minimal implementations)
type MockCodeVersionRepository struct{}

func (m *MockCodeVersionRepository) Create(version *models.CodeVersion) error { return nil }
func (m *MockCodeVersionRepository) FindBySessionID(sessionID string, limit int) ([]models.CodeVersion, error) {
	return nil, nil
}
func (m *MockCodeVersionRepository) GetLatest(sessionID string) (*models.CodeVersion, error) {
	return nil, nil
}

type MockTerminalCommandRepository struct{}

func (m *MockTerminalCommandRepository) Create(cmd *models.TerminalCommand) error { return nil }
func (m *MockTerminalCommandRepository) FindBySessionID(sessionID string, limit int) ([]models.TerminalCommand, error) {
	return nil, nil
}
func (m *MockTerminalCommandRepository) GetAll(sessionID string) ([]models.TerminalCommand, error) {
	return nil, nil
}

type MockFileTreeRepository struct{}

func (m *MockFileTreeRepository) Create(node *models.FileTreeNode) error { return nil }
func (m *MockFileTreeRepository) Update(node *models.FileTreeNode) error { return nil }
func (m *MockFileTreeRepository) Delete(sessionID, path string) error    { return nil }
func (m *MockFileTreeRepository) FindBySessionID(sessionID string) ([]models.FileTreeNode, error) {
	return nil, nil
}
func (m *MockFileTreeRepository) FindByPath(sessionID, path string) (*models.FileTreeNode, error) {
	return nil, nil
}
func (m *MockFileTreeRepository) FindByParentPath(sessionID, parentPath string) ([]models.FileTreeNode, error) {
	return nil, nil
}

type MockIDEStateRepository struct{}

func (m *MockIDEStateRepository) Create(state *models.IDEState) error { return nil }
func (m *MockIDEStateRepository) Update(state *models.IDEState) error { return nil }
func (m *MockIDEStateRepository) Upsert(state *models.IDEState) error { return nil }
func (m *MockIDEStateRepository) FindBySessionID(sessionID string) (*models.IDEState, error) {
	return nil, nil
}
