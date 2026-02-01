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

// NewBaseData creates a base data structure with user info and title
func (h *Handler) NewBaseData(userID interface{}, title string) dto.BaseData {
	return dto.BaseData{
		UserID: userID,
		Title:  title,
	}
}
