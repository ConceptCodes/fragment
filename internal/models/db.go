package models

import (
	"time"

	"gorm.io/gorm"
)

type Event struct {
	gorm.Model

	IPAddress string `gorm:"index"`
	EventType string `gorm:"index"`
	TraceID   string `gorm:"index"`
	SessionID uint   `gorm:"index"`
}

// Session represents a collaborative coding session
type Session struct {
	gorm.Model

	IPAddress string `gorm:"index"`
	UserAgent string
	Guests    []string `gorm:"type:text[]"`

	// Session identifier (UUID)
	SessionID string `gorm:"uniqueIndex;not null;unique"`

	// Language for the session (go, typescript, javascript, python)
	Language string `gorm:"not null"`

	// Current code state in the session
	Code string `gorm:"type:text"`

	// Session expiration time (1 week after creation)
	ExpiresAt time.Time `gorm:"not null;index"`

	// Whether session is still accessible (expired but data retained)
	IsActive bool `gorm:"default:true"`

	// Related events, messages, and logs
	Events        []Event        `gorm:"foreignKey:SessionID;references:SessionID"`
	Messages      []Message      `gorm:"foreignKey:SessionID;references:SessionID"`
	ExecutionLogs []ExecutionLog `gorm:"foreignKey:SessionID;references:SessionID"`
	ChatMessages  []ChatMessage  `gorm:"foreignKey:SessionID;references:SessionID"`

	// Users currently in session (for WebSocket tracking)
	CurrentUsers int `gorm:"default:0"`
}

type Message struct {
	gorm.Model

	IPAddress string `gorm:"index"`
	TraceID   string `gorm:"index"`
	SessionID uint   `gorm:"index"`
	Content   string
}

// ExecutionLog stores code execution results
type ExecutionLog struct {
	gorm.Model

	SessionID string    `gorm:"not null;index"`
	Code      string    `gorm:"type:text;not null"`
	Output    string    `gorm:"type:text"`
	Error     string    `gorm:"type:text"`
	Language  string    `gorm:"not null"`
	Timestamp time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

// ChatMessage stores collaborative chat messages
type ChatMessage struct {
	gorm.Model

	SessionID string    `gorm:"not null;index"`
	Username  string    `gorm:"not null;size:100"`
	Message   string    `gorm:"type:text;not null"`
	Timestamp time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

// SessionData represents data for session page
type SessionData struct {
	SessionID string
	Language  string
	Code      string
}
