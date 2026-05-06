package repository

import (
	"gorm.io/gorm"

	"github.com/conceptcodes/fragment-go/internal/models"
)

type CodeVersionRepository interface {
	Create(version *models.CodeVersion) error
	FindBySessionID(sessionID string, limit int) ([]models.CodeVersion, error)
	GetLatest(sessionID string) (*models.CodeVersion, error)
}

type GormCodeVersionRepository struct {
	db *gorm.DB
}

func NewCodeVersionRepository(db *gorm.DB) CodeVersionRepository {
	return &GormCodeVersionRepository{db: db}
}

func (r *GormCodeVersionRepository) Create(version *models.CodeVersion) error {
	return r.db.Create(version).Error
}

func (r *GormCodeVersionRepository) FindBySessionID(sessionID string, limit int) ([]models.CodeVersion, error) {
	var versions []models.CodeVersion
	err := r.db.Where("session_id = ?", sessionID).
		Order("timestamp DESC").
		Limit(limit).
		Find(&versions).Error
	return versions, err
}

func (r *GormCodeVersionRepository) GetLatest(sessionID string) (*models.CodeVersion, error) {
	var version models.CodeVersion
	err := r.db.Where("session_id = ?", sessionID).
		Order("timestamp DESC").
		First(&version).Error
	if err != nil {
		return nil, err
	}
	return &version, nil
}
