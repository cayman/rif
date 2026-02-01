package dto

import (
	"rif/internal/models"
	"rif/internal/web/pagination"
)

type MenuItem struct {
	ID    int64
	Label string
	Link  string
}

// PageData holds data for rendering templates
type PageData struct {
	Title    string
	Headline string
	User     interface{} // User ID or User object

	// Navigation & Sidebar
	Classifiers []models.Classifier
	Heads       []models.Term
	Tags        []models.Term
	RandomNode  *models.Node
	Stats       map[string]int64
	HeaderNode  *models.Node
	Menu        []models.Term // For backward compatibility if needed

	// Content
	Nodes []models.Node
	Node  *models.Node
	Next  *models.Node
	Prev  *models.Node

	// Current Context
	CurrentTerm *models.Term // For TermView

	// Pagination
	Page       int
	TotalPages int
	Paginator  []pagination.PageItem

	// Form
	Action string
	Error  string
}
