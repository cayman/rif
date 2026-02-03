package dto

import "rif/internal/models"

type NavData struct {
	Menu       []models.Classifier
	HeaderNode *models.Node
}

type SidebarData struct {
	Heads      []models.Term
	Tags       []models.Term
	Stats      map[string]int64
	RandomNode *models.Node
}
