package renderer

import (
	"context"
	"log"
	"net/http"

	"rif/internal/consts/keys"
	"rif/internal/dto"
	"rif/internal/models"
	"rif/internal/web"
	"rif/internal/web/components/auth"
	"rif/internal/web/components/layout"
	"rif/internal/web/components/node"

	"github.com/a-h/templ"
)

type Renderer struct {
}

func New() *Renderer {
	return &Renderer{}
}

// Render renders a page based on data type
func (r *Renderer) Render(w http.ResponseWriter, req *http.Request, data dto.PageData) {
	ctx := req.Context()

	// 1. Prepare layout context
	pageCtx := dto.PageContext{
		User: getFromContext[*models.User](ctx, keys.User),
	}

	if val := ctx.Value(keys.Nav); val != nil {
		pageCtx.Nav = val.(*dto.NavData)
	}

	if val := ctx.Value(keys.Sidebar); val != nil {
		pageCtx.Sidebar = val.(*dto.SidebarData)
	}

	// 2. Select content component based on data type
	var content templ.Component

	switch d := data.(type) {
	case *dto.ListPageData:
		content = node.List(d, pageCtx.User)
	case *dto.NodeWithCommentsPage:
		content = node.Detail(d, pageCtx.User)
	case *dto.FormPageData:
		content = node.Form(d)
	case *dto.LoginData:
		content = auth.Login(d)
	default:
		http.Error(w, "Unknown data type for rendering", http.StatusInternalServerError)
		return
	}

	// 3. Wrap component in Base layout
	baseLayout := layout.Base(data.GetTitle(), content, pageCtx)

	w.Header().Set(web.HeaderContentType, web.ContentTypeHTML)

	// 4. Render
	if err := baseLayout.Render(ctx, w); err != nil {
		log.Printf("Failed to render template: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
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
