package repository

import (
	"github.com/conceptcodes/fragment-go/internal/models"
	"gorm.io/gorm"
)

type ChatRepository interface {
	GetHistory(sessionID string) ([]models.ChatMessage, error)
	SaveMessage(message *models.ChatMessage) error
}

type GormChatRepository struct {
	db *gorm.DB
}

func NewChatRepository(db *gorm.DB) ChatRepository {
	return &GormChatRepository{db: db}
}

func (r *GormChatRepository) GetHistory(sessionID string) ([]models.ChatMessage, error) {
	var chatHistory []models.ChatMessage
	err := r.db.Where("session_id = ?", sessionID).Order("timestamp ASC").Find(&chatHistory).Error
	return chatHistory, err
}

func (r *GormChatRepository) SaveMessage(message *models.ChatMessage) error {
	return r.db.Create(message).Error
}
