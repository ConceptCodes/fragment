package repository

import (
	"gorm.io/gorm"

	"github.com/conceptcodes/fragment-go/internal/models"
)

type IDEStateRepository interface {
	Create(state *models.IDEState) error
	Update(state *models.IDEState) error
	FindBySessionID(sessionID string) (*models.IDEState, error)
	Upsert(state *models.IDEState) error
}

type GormIDEStateRepository struct {
	db *gorm.DB
}

func NewIDEStateRepository(db *gorm.DB) IDEStateRepository {
	return &GormIDEStateRepository{db: db}
}

func (r *GormIDEStateRepository) Create(state *models.IDEState) error {
	return r.db.Create(state).Error
}

func (r *GormIDEStateRepository) Update(state *models.IDEState) error {
	return r.db.Save(state).Error
}

func (r *GormIDEStateRepository) FindBySessionID(sessionID string) (*models.IDEState, error) {
	var state models.IDEState
	err := r.db.Where("session_id = ?", sessionID).First(&state).Error
	if err != nil {
		return nil, err
	}
	return &state, nil
}

func (r *GormIDEStateRepository) Upsert(state *models.IDEState) error {
	// Try to find existing state
	var existing models.IDEState
	err := r.db.Where("session_id = ?", state.SessionID).First(&existing).Error

	if err == gorm.ErrRecordNotFound {
		// Create new
		return r.db.Create(state).Error
	} else if err != nil {
		return err
	}

	// Update existing
	state.ID = existing.ID
	return r.db.Save(state).Error
}
