package middleware

import (
	"rif/internal/cache"
	"rif/internal/repository"
	"rif/internal/service"
)

type Middleware struct {
	AuthService     *service.AuthService
	NodeService     *service.NodeService
	TaxonomyService *service.TaxonomyService
	CommentRepo     *repository.CommentRepository
	PagesCache      *cache.PagesCache
}

func New(
	authService *service.AuthService,
	nodeService *service.NodeService,
	taxonomyService *service.TaxonomyService,
	commentRepo *repository.CommentRepository,
	pagesCache *cache.PagesCache,
) *Middleware {
	return &Middleware{
		AuthService:     authService,
		NodeService:     nodeService,
		TaxonomyService: taxonomyService,
		CommentRepo:     commentRepo,
		PagesCache:      pagesCache,
	}
}
