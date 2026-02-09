package dto

import "rif/internal/models"

// PageContext wraps page data and layout data for the template
type PageContext struct {
	Data    PageData
	Nav     *NavData
	Sidebar *SidebarData
	User    *models.User // Global user context
}
