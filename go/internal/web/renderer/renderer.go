package renderer

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"path/filepath"

	"rif/internal/consts/errs"
	"rif/internal/dto"
	"rif/internal/web"
	"rif/internal/web/templates"
)

type Renderer struct {
}

func New() *Renderer {
	return &Renderer{}
}

func (r *Renderer) Render(w http.ResponseWriter, req *http.Request, pageName string, data interface{}) {
	// Create context wrapper
	provider := NewLayoutContextProvider(req.Context())
	var ctxData interface{}

	// Wrap data
	switch v := data.(type) {
	case *dto.ListPage:
		ctxData = &ListPageContext{ListPage: v, LayoutContextProvider: provider}
	case *dto.NodePage:
		ctxData = &NodePageContext{NodePage: v, LayoutContextProvider: provider}
	case *dto.FormPage:
		ctxData = &FormPageContext{FormPage: v, LayoutContextProvider: provider}
	default:
		ctxData = data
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
	err = tmpl.ExecuteTemplate(&buf, web.TemplateNameBase, ctxData)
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
