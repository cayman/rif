package dto

import "rif/internal/models"

// LayoutContext contains common layout data (Nav, Sidebar)
type LayoutContext struct {
	Nav        []models.Classifier // Renamed from Menu
	Heads      []models.Term
	Tags       []models.Term
	Stats      map[string]int64
	RandomNode *models.Node // Sidebar
	HeaderNode *models.Node // Header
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
