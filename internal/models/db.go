package models

import "gorm.io/gorm"

type Event struct {
	gorm.Model

	IPAddress string `gorm:"index"`
	EventType string `gorm:"index"`
	TraceID   string `gorm:"index"`
	SessionID uint   `gorm:"index"`
}

type Session struct {
	gorm.Model

	IPAddress string `gorm:"index"`
	UserAgent string
	Guests    []string  `gorm:"type:text[]"`
	SessionID string    `gorm:"uniqueIndex;not null;unique"`
	Events    []Event   `gorm:"foreignKey:SessionID;references:SessionID"`
	Messages  []Message `gorm:"foreignKey:SessionID;references:SessionID"`
}

type Message struct {
	gorm.Model

	IPAddress string `gorm:"index"`
	TraceID   string `gorm:"index"`
	SessionID uint   `gorm:"index"`
	Content   string
}
