package repository

import (
	"rif/internal/models"

	"gorm.io/gorm"
)

type ClassifierRepository struct {
	DB *gorm.DB
}

func NewClassifierRepository(db *gorm.DB) *ClassifierRepository {
	return &ClassifierRepository{DB: db}
}

func (r *ClassifierRepository) FindAll() ([]models.Classifier, error) {
	var classifiers []models.Classifier
	err := r.DB.Order("`order` ASC").Find(&classifiers).Error
	return classifiers, err
}

func (r *ClassifierRepository) FindByCode(code string) (*models.Classifier, error) {
	var classifier models.Classifier
	err := r.DB.Where("code = ?", code).First(&classifier).Error
	return &classifier, err
}

// Added missing method
func (r *ClassifierRepository) FindByID(id int64) (*models.Classifier, error) {
	var classifier models.Classifier
	err := r.DB.First(&classifier, id).Error
	return &classifier, err
}
