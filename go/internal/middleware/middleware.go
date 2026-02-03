package middleware

import (
	"rif/internal/repository"
	"rif/internal/service"
)

type Middleware struct {
	AuthService     *service.AuthService
	NodeService     *service.NodeService
	TaxonomyService *service.TaxonomyService
	CacheService    *service.CacheService // Renamed from PagesCache
	CommentRepo     *repository.CommentRepository
}

func New(
	authService *service.AuthService,
	nodeService *service.NodeService,
	taxonomyService *service.TaxonomyService,
	cacheService *service.CacheService,
	commentRepo *repository.CommentRepository,
) *Middleware {
	return &Middleware{
		AuthService:     authService,
		NodeService:     nodeService,
		TaxonomyService: taxonomyService,
		CacheService:    cacheService,
		CommentRepo:     commentRepo,
	}
}
