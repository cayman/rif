package templates

import (
	"fmt"
	"html/template"
	"rif/internal/web"
)

// GetURLFuncMap returns URL helper functions
func GetURLFuncMap() template.FuncMap {
	return template.FuncMap{
		"urlNodeView":       urlNodeView,
		"urlNodeEdit":       urlNodeEdit,
		"urlNodeDelete":     urlNodeDelete,
		"urlNodeAdd":        urlNodeAdd,
		"urlTermView":       urlTermView,
		"urlClassifierView": urlClassifierView,
		"urlLogin":          urlLogin,
		"urlLogout":         urlLogout,
		"urlSearch":         urlSearch,
		"urlHome":           urlHome,
	}
}

// Node URLs

func urlNodeView(id int64) string {
	return fmt.Sprintf(web.PathNodeView, id)
}

func urlNodeEdit(id int64) string {
	return fmt.Sprintf(web.PathNodeEdit, id)
}

func urlNodeDelete(id int64) string {
	return fmt.Sprintf(web.PathNodeDelete, id)
}

func urlNodeAdd() string {
	return web.PathNodeAdd
}

// Taxonomy URLs

func urlTermView(id int64) string {
	return fmt.Sprintf(web.PathTermView, id)
}

func urlClassifierView(id int64) string {
	return fmt.Sprintf(web.PathClassifierView, id)
}

// Auth URLs

func urlLogin() string {
	return web.PathLogin
}

func urlLogout() string {
	return web.PathLogout
}

// Search URLs

func urlSearch() string {
	return web.PathSearch
}

// Home URL

func urlHome() string {
	return web.PathHome
}
