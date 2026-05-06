package repository

import (
	"gorm.io/gorm"

	"github.com/conceptcodes/fragment-go/internal/models"
)

type EventLogRepository interface {
	Create(user *models.Event) error
}

type GormEventLogRepository struct {
	db *gorm.DB
}

func NewEventLogRepository(db *gorm.DB) EventLogRepository {
	return &GormEventLogRepository{db: db}
}

func (r *GormEventLogRepository) Create(log *models.Event) error {
	return r.db.Create(log).Error
}
