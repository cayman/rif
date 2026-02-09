package main

//go:generate templ generate

import (
	"log"
	"net/http"
	"os"
	"rif/internal/consts/env"
	"time"

	"rif/internal/database"
	"rif/internal/handlers"
	"rif/internal/middleware"
	"rif/internal/repository"
	"rif/internal/service"
	"rif/internal/web/renderer"
	"rif/internal/web/router"
)

func main() {
	db, err := database.New()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Secret key for session signing
	sessionKey := []byte(os.Getenv(env.EnvSessionKey))
	if len(sessionKey) == 0 {
		log.Println("Warning: RIF_SESSION_KEY not set, using default dev key")
		sessionKey = []byte("super-secret-key-please-change")
	}

	// Repositories
	nodeRepo := repository.NewNodeRepository(db)
	termRepo := repository.NewTermRepository(db)
	classifierRepo := repository.NewClassifierRepository(db)
	commentRepo := repository.NewCommentRepository(db)

	// Services
	nodeService := service.NewNodeService(nodeRepo)
	taxonomyService := service.NewTaxonomyService(termRepo, classifierRepo)
	authService := service.NewAuthService(db, sessionKey)
	commentService := service.NewCommentService(commentRepo)
	cacheService := service.NewCacheService(1000, 5*time.Minute)

	// Renderer
	rnd := renderer.New()

	// Handlers & Middleware
	handler := handlers.New(nodeService, taxonomyService, authService, commentService, rnd)
	mw := middleware.New(authService, nodeService, taxonomyService, cacheService, commentRepo)

	// Router
	r := router.New(handler, mw)

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}
}
