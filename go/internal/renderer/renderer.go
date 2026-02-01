package renderer

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"path/filepath"

	"rif/internal/web/templates"
	"rif/internal/web/urls"
)

func Render(w http.ResponseWriter, pageName string, data interface{}) {
	// Start with base helpers
	funcMap := templates.GetBaseFuncMap()

	// Merge URL helpers
	for k, v := range urls.GetFuncMap() {
		funcMap[k] = v
	}

	files := []string{
		"templates/layouts/base.html",
		filepath.Join("templates", "pages", pageName),
	}

	partials, err := filepath.Glob("templates/partials/*.html")
	if err != nil {
		log.Printf("Error globbing partials: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	files = append(files, partials...)

	tmpl, err := template.New("base.html").Funcs(funcMap).ParseFiles(files...)
	if err != nil {
		log.Printf("Template parsing error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	var buf bytes.Buffer
	err = tmpl.ExecuteTemplate(&buf, "base", data)
	if err != nil {
		log.Printf("Template execution error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}
