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
	"rif/internal/models"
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

func (r *Renderer) Render(w http.ResponseWriter, req *http.Request, pageName string, data interface{}) {
	// Create context wrapper
	ctxData := createPageContextData(req.Context(), data)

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

func createPageContextData(ctx context.Context, data interface{}) interface{} {
	// Extract layout data
	var lc dto.LayoutContext
	if val := ctx.Value(keys.Nav); val != nil {
		lc.Nav = val.([]models.Classifier)
	}
	if val := ctx.Value(keys.Heads); val != nil {
		lc.Heads = val.([]models.Term)
	}
	if val := ctx.Value(keys.Tags); val != nil {
		lc.Tags = val.([]models.Term)
	}
	if val := ctx.Value(keys.Stats); val != nil {
		lc.Stats = val.(map[string]int64)
	}
	if val := ctx.Value(keys.RandomNode); val != nil {
		lc.RandomNode = val.(*models.Node)
	}
	if val := ctx.Value(keys.HeaderNode); val != nil {
		lc.HeaderNode = val.(*models.Node)
	}

	// Wrap data
	switch v := data.(type) {
	case *dto.ListPage:
		return &dto.ListPageContext{ListPage: v, LayoutContext: lc}
	case *dto.NodePage:
		return &dto.NodePageContext{NodePage: v, LayoutContext: lc}
	case *dto.FormPage:
		return &dto.FormPageContext{FormPage: v, LayoutContext: lc}
	default:
		// If unknown type, return as is
		return data
	}
}
