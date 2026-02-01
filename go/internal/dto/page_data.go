package dto

import (
	"rif/internal/models"
	"rif/internal/web/pagination"
)

// PageData holds data for rendering templates
type PageData struct {
	Title    string
	Headline string
	User     interface{} // User ID or User object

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
