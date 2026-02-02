package handlers

import (
	"net/http"
	"rif/internal/consts/keys"
	"rif/internal/dto"
	"rif/internal/service"
	"rif/internal/web/renderer"
	"strconv"
)

type Handler struct {
	NodeService     *service.NodeService
	TaxonomyService *service.TaxonomyService
	AuthService     *service.AuthService
	Renderer        *renderer.Renderer
}

func New(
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

// GetUserID extracts user ID from context
func (h *Handler) GetUserID(r *http.Request) int64 {
	userID := r.Context().Value(keys.UserID)
	if idStr, ok := userID.(string); ok {
		if uid, err := strconv.ParseInt(idStr, 10, 64); err == nil {
			return uid
		}
	}
	return 0
}
