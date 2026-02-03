package renderer

import (
	"bytes"
	"context"
	"html/template"
	"log"
	"net/http"
	"path/filepath"

	"rif/internal/consts/errs"
	"rif/internal/consts/keys"
	"rif/internal/dto"
	"rif/internal/web"
	"rif/internal/web/templates"
)

type Renderer struct {
}

func New() *Renderer {
	return &Renderer{}
}

func (r *Renderer) Render(w http.ResponseWriter, req *http.Request, pageName string, data dto.PageData) {
	ctx := req.Context()

	// Prepare view data
	viewData := dto.PageContext{
		Data:   data,
		UserID: getFromContext[int64](ctx, keys.UserID),
	}

	// Layout Data from Context
	if val := ctx.Value(keys.Nav); val != nil {
		viewData.Nav = val.(*dto.NavData)
	}

	if val := ctx.Value(keys.Sidebar); val != nil {
		viewData.Sidebar = val.(*dto.SidebarData)
	}

	files := []string{
		web.TemplateLayoutBase,
		filepath.Join(web.TemplateViewsDir, pageName),
	}

	partials, err := filepath.Glob(web.TemplatePartials)
	if err != nil {
		log.Printf("Error globbing partials: %v", err)
		http.Error(w, errs.InternalServer, http.StatusInternalServerError)
		return
	}
	files = append(files, partials...)

	// Chain Funcs calls
	tmpl := template.New(web.TemplateFileBase).
		Funcs(templates.GetBaseFuncMap()).
		Funcs(templates.GetURLFuncMap())

	tmpl, err = tmpl.ParseFiles(files...)
	if err != nil {
		log.Printf("Template parsing error: %v", err)
		http.Error(w, errs.InternalServer, http.StatusInternalServerError)
		return
	}

	var buf bytes.Buffer
	err = tmpl.ExecuteTemplate(&buf, web.TemplateNameBase, viewData)
	if err != nil {
		log.Printf("Template execution error: %v", err)
		http.Error(w, errs.InternalServer, http.StatusInternalServerError)
		return
	}

	w.Header().Set(web.HeaderContentType, web.ContentTypeHTML)
	if _, err := w.Write(buf.Bytes()); err != nil {
		log.Printf("Failed to write response: %v", err)
	}
}

// getFromContext safely extracts a value of type T from context
func getFromContext[T any](ctx context.Context, key interface{}) T {
	val := ctx.Value(key)
	if val != nil {
		if v, ok := val.(T); ok {
			return v
		}
	}
	var zero T
	return zero
}
