package service

import (
	"math"
	"rif/internal/consts/roles"
	"rif/internal/models"
	"rif/internal/repository"
)

type TaxonomyService struct {
	TermRepo       *repository.TermRepository
	ClassifierRepo *repository.ClassifierRepository
}

func NewTaxonomyService(termRepo *repository.TermRepository, classifierRepo *repository.ClassifierRepository) *TaxonomyService {
	return &TaxonomyService{
		TermRepo:       termRepo,
		ClassifierRepo: classifierRepo,
	}
}

func (s *TaxonomyService) GetClassifiers() ([]models.Classifier, error) {
	return s.ClassifierRepo.FindAll()
}

func (s *TaxonomyService) GetClassifiersWithTerms() ([]models.Classifier, error) {
	classifiers, err := s.ClassifierRepo.FindAll()
	if err != nil {
		return nil, err
	}
	for i := range classifiers {
		terms, err := s.TermRepo.FindByClassifier(classifiers[i].ID)
		if err == nil {
			classifiers[i].Terms = terms
		}
	}
	return classifiers, nil
}

func (s *TaxonomyService) GetClassifiersByRole(role string) ([]models.Classifier, error) {
	var allowedIDs []int64
	if role == roles.Admin {
		return s.ClassifierRepo.FindAll()
	} else {
		allowedIDs = []int64{models.ClassifierHeadID, models.ClassifierTagID, models.ClassifierPublishID}
	}

	var classifiers []models.Classifier
	all, err := s.ClassifierRepo.FindAll()
	if err != nil {
		return nil, err
	}

	for _, c := range all {
		for _, id := range allowedIDs {
			if c.ID == id {
				classifiers = append(classifiers, c)
				break
			}
		}
	}

	return classifiers, nil
}

func (s *TaxonomyService) GetTerms(classifierID int64) ([]models.Term, error) {
	return s.TermRepo.FindByClassifier(classifierID)
}

func (s *TaxonomyService) GetTermsWithCloud(classifierID int64) ([]models.Term, error) {
	terms, err := s.TermRepo.FindByClassifierWithCount(classifierID)
	if err != nil {
		return nil, err
	}

	if len(terms) == 0 {
		return terms, nil
	}

	minCount := terms[0].Count
	maxCount := terms[0].Count
	for _, t := range terms {
		if t.Count < minCount {
			minCount = t.Count
		}
		if t.Count > maxCount {
			maxCount = t.Count
		}
	}

	minSize := 75.0
	maxSize := 150.0

	for i := range terms {
		if maxCount == minCount {
			terms[i].FontSize = 100
		} else {
			size := minSize + (float64(terms[i].Count-minCount)/float64(maxCount-minCount))*(maxSize-minSize)
			terms[i].FontSize = int(math.Round(size))
		}
	}

	return terms, nil
}

func (s *TaxonomyService) GetTerm(id int64) (*models.Term, error) {
	return s.TermRepo.FindByID(id)
}

func (s *TaxonomyService) GetClassifier(id int64) (*models.Classifier, error) {
	return s.ClassifierRepo.FindByID(id)
}
