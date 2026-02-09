package dto

import (
	"rif/internal/models"
	"rif/internal/web/pagination"
)

// PageData is a marker interface for all page data structures
type PageData interface {
	isPageData()
	GetTitle() string // Helper to get title without casting
}

// BasePageData contains common fields for all pages
type BasePageData struct {
	Title       string
	Headline    string
	CurrentTerm *models.Term // Context for menu highlighting
}

func (b BasePageData) isPageData()      {}
func (b BasePageData) GetTitle() string { return b.Title }

// ListPageData for pages with a list of nodes (Index, Search, Taxonomy)
type ListPageData struct {
	BasePageData // Embedded
	Nodes        []models.Node
	Page         int
	TotalPages   int
	Paginator    []pagination.PageItem
	BaseURL      string // Base URL for pagination (e.g. "/search?q=foo")
}

// NodePageData for single node view (Clean data for API)
type NodePageData struct {
	BasePageData // Embedded
	Node         *models.Node
	Next         *models.Node
	Prev         *models.Node
}

// NodeWithCommentsPage extends NodePageData with comments and form token
type NodeWithCommentsPage struct {
	NodePageData
	Comments []models.Comment
	FormId   string
}

// FormPageData for editing/creating nodes
type FormPageData struct {
	BasePageData              // Embedded
	Node         *models.Node // Optional, for edit
	Action       string
	Error        string
}

// LoginData for authentication page
type LoginData struct {
	BasePageData
	Error string
}
