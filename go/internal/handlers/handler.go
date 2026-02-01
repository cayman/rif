package handlers

import (
	"rif/internal/dto"
	"rif/internal/service"
	"rif/internal/web/renderer"
)

type Handler struct {
	NodeService     *service.NodeService
	TaxonomyService *service.TaxonomyService
	AuthService     *service.AuthService
	Renderer        *renderer.Renderer
}

func NewHandler(
	nodeService *service.NodeService,
	taxonomyService *service.TaxonomyService,
	authService *service.AuthService,
	rnd *renderer.Renderer,
) *Handler {
	return &Handler{
		NodeService:     nodeService,
		TaxonomyService: taxonomyService,
		AuthService:     authService,
		Renderer:        rnd,
	}
}

// NewPageData creates a base PageData with user info
func (h *Handler) NewPageData(userID interface{}) dto.PageData {
	return dto.PageData{
		User: userID,
	}
}
