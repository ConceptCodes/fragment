package repository

import (
	"gorm.io/gorm"

	"github.com/conceptcodes/fragment-go/internal/models"
)

type FileTreeRepository interface {
	Create(node *models.FileTreeNode) error
	Update(node *models.FileTreeNode) error
	Delete(sessionID, path string) error
	FindBySessionID(sessionID string) ([]models.FileTreeNode, error)
	FindByPath(sessionID, path string) (*models.FileTreeNode, error)
	FindByParentPath(sessionID, parentPath string) ([]models.FileTreeNode, error)
}

type GormFileTreeRepository struct {
	db *gorm.DB
}

func NewFileTreeRepository(db *gorm.DB) FileTreeRepository {
	return &GormFileTreeRepository{db: db}
}

func (r *GormFileTreeRepository) Create(node *models.FileTreeNode) error {
	return r.db.Create(node).Error
}

func (r *GormFileTreeRepository) Update(node *models.FileTreeNode) error {
	return r.db.Save(node).Error
}

func (r *GormFileTreeRepository) Delete(sessionID, path string) error {
	return r.db.Where(
		"session_id = ? AND (path = ? OR parent_path = ? OR path LIKE ?)",
		sessionID,
		path,
		path,
		path+"/%",
	).
		Delete(&models.FileTreeNode{}).Error
}

func (r *GormFileTreeRepository) FindBySessionID(sessionID string) ([]models.FileTreeNode, error) {
	var nodes []models.FileTreeNode
	err := r.db.Where("session_id = ?", sessionID).
		Order("parent_path ASC, sort_order ASC, name ASC").
		Find(&nodes).Error
	return nodes, err
}

func (r *GormFileTreeRepository) FindByPath(sessionID, path string) (*models.FileTreeNode, error) {
	var node models.FileTreeNode
	err := r.db.Where("session_id = ? AND path = ?", sessionID, path).
		First(&node).Error
	if err != nil {
		return nil, err
	}
	return &node, nil
}

func (r *GormFileTreeRepository) FindByParentPath(sessionID, parentPath string) ([]models.FileTreeNode, error) {
	var nodes []models.FileTreeNode
	err := r.db.Where("session_id = ? AND parent_path = ?", sessionID, parentPath).
		Order("sort_order ASC, name ASC").
		Find(&nodes).Error
	return nodes, err
}
