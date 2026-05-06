package repository

import (
	"gorm.io/gorm"

	"github.com/conceptcodes/fragment-go/internal/models"
)

type SessionRepository interface {
	Create(user *models.Session) error
	Count() (int64, error)
	FindByID(id string) (*models.Session, error)
	FindBySessionID(sessionID string) (*models.Session, error)
	CountByIpAddress() (int64, error)
	GetAll() ([]models.Session, error)
	DeleteByIP(ip string) error
}

type GormSessionRepository struct {
	db *gorm.DB
}

func NewSessionRepository(db *gorm.DB) SessionRepository {
	return &GormSessionRepository{db: db}
}

func (r *GormSessionRepository) Create(session *models.Session) error {
	return r.db.Create(session).Error
}

func (r *GormSessionRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&models.Session{}).Count(&count).Error
	return count, err
}

func (r *GormSessionRepository) FindByID(id string) (*models.Session, error) {
	var session models.Session
	err := r.db.Where("id = ?", id).First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *GormSessionRepository) FindBySessionID(sessionID string) (*models.Session, error) {
	var session models.Session
	err := r.db.Where("session_id = ?", sessionID).First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *GormSessionRepository) CountByIpAddress() (int64, error) {
	var count int64
	err := r.db.Model(&models.Session{}).Distinct("ip_address").Count(&count).Error
	return count, err
}

func (r *GormSessionRepository) GetAll() ([]models.Session, error) {
	var sessions []models.Session
	err := r.db.Order("created_at desc").Find(&sessions).Error
	return sessions, err
}

func (r *GormSessionRepository) DeleteByIP(ip string) error {
	return r.db.Where("ip_address = ?", ip).Delete(&models.Session{}).Error
}
