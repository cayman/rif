package handlers

import (
	"net/http"
	"rif/internal/consts/keys"
	"rif/internal/models"
	"rif/internal/service"
	"rif/internal/web/renderer"
)

type Handler struct {
	NodeService     *service.NodeService
	TaxonomyService *service.TaxonomyService
	AuthService     *service.AuthService
	CommentService  *service.CommentService
	Renderer        *renderer.Renderer
}

func New(
	nodeService *service.NodeService,
	taxonomyService *service.TaxonomyService,
	authService *service.AuthService,
	commentService *service.CommentService,
	rnd *renderer.Renderer,
) *Handler {
	return &Handler{
		NodeService:     nodeService,
		TaxonomyService: taxonomyService,
		AuthService:     authService,
		CommentService:  commentService,
		Renderer:        rnd,
	}
}

// GetUser extracts user from context
func (h *Handler) GetUser(r *http.Request) *models.User {
	if val := r.Context().Value(keys.User); val != nil {
		return val.(*models.User)
	}
	return nil
}

// GetUserID extracts user ID from context
func (h *Handler) GetUserID(r *http.Request) int64 {
	if val := r.Context().Value(keys.UserID); val != nil {
		return val.(int64)
	}
	return 0
}
