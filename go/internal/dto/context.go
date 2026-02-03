package dto

// PageContext wraps page data and layout data for the template
type PageContext struct {
	Data    PageData
	Nav     *NavData
	Sidebar *SidebarData
	UserID  int64 // Global user context
}
