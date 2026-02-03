package dto

import (
	"rif/internal/models"
	"rif/internal/web/pagination"
)

// BasePage contains common fields for all pages
type BasePage struct {
	Title       string
	Headline    string
	UserID      interface{}
	CurrentTerm *models.Term // Context for menu highlighting
}

// ListPage for pages with a list of nodes (Index, Search, Taxonomy)
type ListPage struct {
	BasePage   // Embedded
	Nodes      []models.Node
	Page       int
	TotalPages int
	Paginator  []pagination.PageItem
}

// NodePage for single node view
type NodePage struct {
	BasePage // Embedded
	Node     *models.Node
	Next     *models.Node
	Prev     *models.Node
}

// FormPage for editing/creating
type FormPage struct {
	BasePage              // Embedded
	Node     *models.Node // Optional, for edit
	Action   string
	Error    string
}
