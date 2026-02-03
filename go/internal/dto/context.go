package dto

import "rif/internal/models"

// LayoutContext contains common layout data (Menu, Sidebar)
type LayoutContext struct {
	Menu       []models.Classifier
	Heads      []models.Term
	Tags       []models.Term
	Stats      map[string]int64
	RandomNode *models.Node
}

// Context Wrappers (ViewModels)

type ListPageContext struct {
	*ListPage
	LayoutContext
}

type NodePageContext struct {
	*NodePage
	LayoutContext
}

type FormPageContext struct {
	*FormPage
	LayoutContext
}
