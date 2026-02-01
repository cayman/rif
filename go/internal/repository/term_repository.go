package repository

import (
	"rif/internal/models"

	"gorm.io/gorm"
)

type TermRepository struct {
	DB *gorm.DB
}

func NewTermRepository(db *gorm.DB) *TermRepository {
	return &TermRepository{DB: db}
}

func (r *TermRepository) FindByID(id int64) (*models.Term, error) {
	var term models.Term
	err := r.DB.Preload("Classifier").First(&term, id).Error
	return &term, err
}

func (r *TermRepository) FindByName(name string, classID int64) (*models.Term, error) {
	var term models.Term
	err := r.DB.Where("name = ? AND class_id = ?", name, classID).First(&term).Error
	return &term, err
}

func (r *TermRepository) FindByClassifier(classID int64) ([]models.Term, error) {
	var terms []models.Term
	err := r.DB.Where("class_id = ?", classID).Order("`order` ASC").Find(&terms).Error
	return terms, err
}

// FindByClassifierWithCount returns terms with node count
func (r *TermRepository) FindByClassifierWithCount(classID int64) ([]models.Term, error) {
	var terms []models.Term
	// Join with node_term and count
	err := r.DB.Table("taxonomy_term").
		Select("taxonomy_term.*, COUNT(node_term.node_id) as count").
		Joins("LEFT JOIN node_term ON node_term.term_id = taxonomy_term.id").
		Where("taxonomy_term.class_id = ?", classID).
		Group("taxonomy_term.id").
		Order("taxonomy_term.order ASC").
		Find(&terms).Error
	return terms, err
}
