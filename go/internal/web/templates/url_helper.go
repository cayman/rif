package templates

import (
	"fmt"
	"html/template"
	"rif/internal/web"
)

// GetURLFuncMap returns URL helper functions
func GetURLFuncMap() template.FuncMap {
	return template.FuncMap{
		"urlNodeDetail":     UrlNodeDetail, // Changed
		"urlNodeEdit":       UrlNodeEdit,
		"urlNodeDelete":     UrlNodeDelete,
		"urlNodeAdd":        UrlNodeAdd,
		"urlTermView":       UrlTermView,
		"urlClassifierView": UrlClassifierView,
		"urlLogin":          UrlLogin,
		"urlLogout":         UrlLogout,
		"urlSearch":         UrlSearch,
		"urlHome":           UrlHome,
		// Backward compatibility alias if needed in templates
		"urlNodeView": UrlNodeDetail,
	}
}

// Node URLs

func UrlNodeDetail(id int64) string {
	return fmt.Sprintf(web.PathNodeDetail, id)
}

func UrlNodeEdit(id int64) string {
	return fmt.Sprintf(web.PathNodeEdit, id)
}

func UrlNodeDelete(id int64) string {
	return fmt.Sprintf(web.PathNodeDelete, id)
}

func UrlNodeAdd() string {
	return web.PathNodeAdd
}

// Taxonomy URLs

func UrlTermView(id int64) string {
	return fmt.Sprintf(web.PathTermView, id)
}

func UrlClassifierView(id int64) string {
	return fmt.Sprintf(web.PathClassifierView, id)
}

// Auth URLs

func UrlLogin() string {
	return web.PathLogin
}

func UrlLogout() string {
	return web.PathLogout
}

// Search URLs

func UrlSearch() string {
	return web.PathSearch
}

// Home URL

func UrlHome() string {
	return web.PathHome
}
