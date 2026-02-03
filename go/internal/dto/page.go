package dto

import (
	"rif/internal/models"
	"rif/internal/web/pagination"
)

// PageData is a marker interface for all page data structures
type PageData interface {
	isPageData()
}

// BasePageData contains common fields for all pages
type BasePageData struct {
	Title       string
	Headline    string
	CurrentTerm *models.Term // Context for menu highlighting
}

func (b BasePageData) isPageData() {}

// ListPageData for pages with a list of nodes (Index, Search, Taxonomy)
type ListPageData struct {
	BasePageData // Embedded
	Nodes        []models.Node
	Page         int
	TotalPages   int
	Paginator    []pagination.PageItem
}

// NodePageData for single node view
type NodePageData struct {
	BasePageData // Embedded
	Node         *models.Node
	Next         *models.Node
	Prev         *models.Node
}

// FormPageData for editing/creating
type FormPageData struct {
	BasePageData              // Embedded
	Node         *models.Node // Optional, for edit
	Action       string
	Error        string
}
