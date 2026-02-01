package urls

import (
	"fmt"
	"html/template"
)

// Node URLs
func NodeView(id int64) string {
	return fmt.Sprintf("/node/%d", id)
}

func NodeEdit(id int64) string {
	return fmt.Sprintf("/node/%d/edit", id)
}

func NodeDelete(id int64) string {
	return fmt.Sprintf("/node/%d/delete", id)
}

func NodeAdd() string {
	return "/node/add"
}

// Taxonomy URLs
func TermView(id int64) string {
	return fmt.Sprintf("/term/%d", id)
}

func ClassifierView(id int64) string {
	return fmt.Sprintf("/classifier/%d", id)
}

// Auth URLs
func Login() string {
	return "/login"
}

func Logout() string {
	return "/logout"
}

// Search URLs
func Search() string {
	return "/search"
}

// Home URL
func Home() string {
	return "/"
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
