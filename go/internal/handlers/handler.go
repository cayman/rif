package handlers

import (
	"rif/internal/service"
)

type Handler struct {
	NodeService     *service.NodeService
	TaxonomyService *service.TaxonomyService
	AuthService     *service.AuthService
	ViewService     *service.ViewService
}

func NewHandler(
	nodeService *service.NodeService,
	taxonomyService *service.TaxonomyService,
	authService *service.AuthService,
	viewService *service.ViewService, // Injected
) *Handler {
	return &Handler{
		NodeService:     nodeService,
		TaxonomyService: taxonomyService,
		AuthService:     authService,
		ViewService:     viewService,
	}
}
