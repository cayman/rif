package repository

import (
	"rif/internal/models"

	"gorm.io/gorm"
)

type CommentRepository struct {
	DB *gorm.DB
}

func NewCommentRepository(db *gorm.DB) *CommentRepository {
	return &CommentRepository{DB: db}
}

func (r *CommentRepository) Create(comment *models.Comment) error {
	return r.DB.Create(comment).Error
}

func (r *CommentRepository) GetByNodeID(nodeID int64) ([]models.Comment, error) {
	var comments []models.Comment
	err := r.DB.Where("node_id = ?", nodeID).Order("date ASC").Find(&comments).Error
	return comments, err
}

func (r *CommentRepository) CountCommentsSpam(ip string) (int64, error) {
	var count int64
	// Assuming level 0 or specific logic defines spam, or just count by IP
	// The PHP code had: countByIp($ip,$level=null)
	err := r.DB.Model(&models.Comment{}).Where("ip = ?", ip).Count(&count).Error
	return count, err
}
