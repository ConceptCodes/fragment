package repository

import (
	"gorm.io/gorm"

	"github.com/conceptcodes/fragment-go/internal/models"
)

type TerminalCommandRepository interface {
	Create(cmd *models.TerminalCommand) error
	FindBySessionID(sessionID string, limit int) ([]models.TerminalCommand, error)
	GetAll(sessionID string) ([]models.TerminalCommand, error)
}

type GormTerminalCommandRepository struct {
	db *gorm.DB
}

func NewTerminalCommandRepository(db *gorm.DB) TerminalCommandRepository {
	return &GormTerminalCommandRepository{db: db}
}

func (r *GormTerminalCommandRepository) Create(cmd *models.TerminalCommand) error {
	return r.db.Create(cmd).Error
}

func (r *GormTerminalCommandRepository) FindBySessionID(sessionID string, limit int) ([]models.TerminalCommand, error) {
	var commands []models.TerminalCommand
	err := r.db.Where("session_id = ?", sessionID).
		Order("timestamp ASC").
		Limit(limit).
		Find(&commands).Error
	return commands, err
}

func (r *GormTerminalCommandRepository) GetAll(sessionID string) ([]models.TerminalCommand, error) {
	var commands []models.TerminalCommand
	err := r.db.Where("session_id = ?", sessionID).
		Order("timestamp ASC").
		Find(&commands).Error
	return commands, err
}
