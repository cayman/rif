package renderer

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"path/filepath"

	"rif/internal/consts/errs"
	"rif/internal/service"
	"rif/internal/web"
	"rif/internal/web/templates"
)

type Renderer struct {
	NodeService     *service.NodeService
	TaxonomyService *service.TaxonomyService
	AuthService     *service.AuthService
}

func New(nodeService *service.NodeService, taxonomyService *service.TaxonomyService, authService *service.AuthService) *Renderer {
	return &Renderer{
		NodeService:     nodeService,
		TaxonomyService: taxonomyService,
		AuthService:     authService,
	}
}

func (r *Renderer) Render(w http.ResponseWriter, pageName string, data interface{}) {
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
		Funcs(templates.GetURLFuncMap()).
		Funcs(templates.GetFetchFuncMap(r.NodeService, r.TaxonomyService, r.AuthService))

	tmpl, err = tmpl.ParseFiles(files...)
	if err != nil {
		log.Printf("Template parsing error: %v", err)
		http.Error(w, errs.InternalServer, http.StatusInternalServerError)
		return
	}

	var buf bytes.Buffer
	err = tmpl.ExecuteTemplate(&buf, web.TemplateNameBase, data)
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
