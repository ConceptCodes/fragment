package repository

import (
	"github.com/conceptcodes/fragment-go/internal/models"
	"gorm.io/gorm"
)

type AdminRepository interface {
	Create(user *models.AdminUser) error
	GetByEmail(email string) (*models.AdminUser, error)
}

type adminRepository struct {
	db *gorm.DB
}

func NewAdminRepository(db *gorm.DB) AdminRepository {
	return &adminRepository{db: db}
}

func (r *adminRepository) Create(user *models.AdminUser) error {
	return r.db.Create(user).Error
}

func (r *adminRepository) GetByEmail(email string) (*models.AdminUser, error) {
	var user models.AdminUser
	err := r.db.Where("email = ?", email).First(&user).Error
	return &user, err
}

// BlockedIPRepository handles blocked IP operations
type BlockedIPRepository interface {
	Block(ip string, reason string, bannedBy string) error
	IsBlocked(ip string) (bool, error)
}

type blockedIPRepository struct {
	db *gorm.DB
}

func NewBlockedIPRepository(db *gorm.DB) BlockedIPRepository {
	return &blockedIPRepository{db: db}
}

func (r *blockedIPRepository) Block(ip string, reason string, bannedBy string) error {
	block := models.BlockedIP{
		IPAddress: ip,
		Reason:    reason,
		BannedBy:  bannedBy,
	}
	// Use FirstOrCreate to avoid duplicates if IP is already banned
	return r.db.Where(models.BlockedIP{IPAddress: ip}).
		Assign(models.BlockedIP{Reason: reason, BannedBy: bannedBy}).
		FirstOrCreate(&block).Error
}

func (r *blockedIPRepository) IsBlocked(ip string) (bool, error) {
	var count int64
	err := r.db.Model(&models.BlockedIP{}).Where("ip_address = ?", ip).Count(&count).Error
	return count > 0, err
}
