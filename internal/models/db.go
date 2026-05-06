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
	Events        []Event           `gorm:"foreignKey:SessionID;references:SessionID"`
	Messages      []Message         `gorm:"foreignKey:SessionID;references:SessionID"`
	ExecutionLogs []ExecutionLog    `gorm:"foreignKey:SessionID;references:SessionID"`
	ChatMessages  []ChatMessage     `gorm:"foreignKey:SessionID;references:SessionID"`
	CodeVersions  []CodeVersion     `gorm:"foreignKey:SessionID;references:SessionID"`
	TerminalCmds  []TerminalCommand `gorm:"foreignKey:SessionID;references:SessionID"`
	FileTreeNodes []FileTreeNode    `gorm:"foreignKey:SessionID;references:SessionID"`
	IDEState      *IDEState         `gorm:"foreignKey:SessionID;references:SessionID"`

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

// CodeVersion stores version history for audit trail
type CodeVersion struct {
	gorm.Model

	SessionID  string    `gorm:"not null;index"`
	Code       string    `gorm:"type:text;not null"`
	Language   string    `gorm:"not null"`
	Username   string    `gorm:"size:100"`
	ChangeType string    `gorm:"size:50"` // "edit", "save", "auto-save"
	Timestamp  time.Time `gorm:"default:CURRENT_TIMESTAMP;index"`
}

// TerminalCommand stores terminal command history and output
type TerminalCommand struct {
	gorm.Model

	SessionID string    `gorm:"not null;index"`
	Command   string    `gorm:"type:text;not null"`
	Output    string    `gorm:"type:text"`
	ExitCode  int       `gorm:"default:0"`
	Username  string    `gorm:"size:100"`
	Timestamp time.Time `gorm:"default:CURRENT_TIMESTAMP;index"`
}

// FileTreeNode represents a file or folder in the session's file tree
type FileTreeNode struct {
	gorm.Model

	SessionID  string `gorm:"not null;index"`
	Path       string `gorm:"not null;index"` // Full path, e.g., "/src/main.go"
	Name       string `gorm:"not null"`
	IsFolder   bool   `gorm:"default:false"`
	ParentPath string `gorm:"index"`         // Path of parent folder
	Content    string `gorm:"type:text"`     // File content (null for folders)
	IsExpanded bool   `gorm:"default:false"` // For folders, whether expanded in UI
	SortOrder  int    `gorm:"default:0"`     // For custom ordering
	CreatedBy  string `gorm:"size:100"`
	UpdatedAt  time.Time
}

// IDEState stores UI state for session restoration
type IDEState struct {
	gorm.Model

	SessionID string `gorm:"uniqueIndex;not null"`

	// Panel states
	TerminalHeight      int  `gorm:"default:300"` // Terminal panel height in pixels
	SidebarWidth        int  `gorm:"default:250"` // File explorer width in pixels
	IsSidebarCollapsed  bool `gorm:"default:false"`
	IsTerminalCollapsed bool `gorm:"default:false"`
	IsChatCollapsed     bool `gorm:"default:true"`

	// Editor state
	CursorLine     int    `gorm:"default:1"`
	CursorColumn   int    `gorm:"default:1"`
	ScrollTop      int    `gorm:"default:0"`
	ActiveFilePath string `gorm:"size:500"` // Currently open file

	// Terminal state
	TerminalScrollTop int `gorm:"default:0"`

	// Last updated
	UpdatedAt time.Time
}

// AdminUser represents an administrator account
type AdminUser struct {
	gorm.Model
	Email        string `gorm:"uniqueIndex;not null;size:255"`
	PasswordHash string `gorm:"not null"`
}

// BlockedIP represents an IP address that has been banned
type BlockedIP struct {
	gorm.Model
	IPAddress string `gorm:"uniqueIndex;not null;size:50"`
	Reason    string `gorm:"size:255"`
	// Who banned this IP
	BannedBy string `gorm:"size:100"`
}
