package middleware

import (
	"rif/internal/service"
)

type Middleware struct {
	AuthService *service.AuthService
	CommentRepo interface {
		CountCommentsSpam(ip string) (int64, error)
	}
}

func New(authService *service.AuthService, commentRepo interface {
	CountCommentsSpam(ip string) (int64, error)
}) *Middleware {
	return &Middleware{
		AuthService: authService,
		CommentRepo: commentRepo,
	}
}
