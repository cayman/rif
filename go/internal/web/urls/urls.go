package urls

import (
	"fmt"
	"html/template"
	"rif/internal/web"
)

// Node URLs
func NodeView(id int64) string {
	return fmt.Sprintf(web.PathNodeView, id)
}

func NodeEdit(id int64) string {
	return fmt.Sprintf(web.PathNodeEdit, id)
}

func NodeDelete(id int64) string {
	return fmt.Sprintf(web.PathNodeDelete, id)
}

func NodeAdd() string {
	return web.PathNodeAdd
}

// Taxonomy URLs
func TermView(id int64) string {
	return fmt.Sprintf(web.PathTermView, id)
}

func ClassifierView(id int64) string {
	return fmt.Sprintf(web.PathClassifierView, id)
}

// Auth URLs
func Login() string {
	return web.PathLogin
}

func Logout() string {
	return web.PathLogout
}

// Search URLs
func Search() string {
	return web.PathSearch
}

// Home URL
func Home() string {
	return web.PathHome
}

// GetFuncMap returns a template.FuncMap with all URL helpers
func GetFuncMap() template.FuncMap {
	return template.FuncMap{
		"urlNodeView":       NodeView,
		"urlNodeEdit":       NodeEdit,
		"urlNodeDelete":     NodeDelete,
		"urlNodeAdd":        NodeAdd,
		"urlTermView":       TermView,
		"urlClassifierView": ClassifierView,
		"urlLogin":          Login,
		"urlLogout":         Logout,
		"urlSearch":         Search,
		"urlHome":           Home,
	}
}
