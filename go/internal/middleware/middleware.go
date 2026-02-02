package middleware

import (
	"rif/internal/cache"
	"rif/internal/repository"
	"rif/internal/service"
)

type Middleware struct {
	AuthService *service.AuthService
	CommentRepo *repository.CommentRepository
	PagesCache  *cache.PagesCache
}

func New(authService *service.AuthService, commentRepo *repository.CommentRepository, pagesCache *cache.PagesCache) *Middleware {
	return &Middleware{
		AuthService: authService,
		CommentRepo: commentRepo,
		PagesCache:  pagesCache,
	}
}
