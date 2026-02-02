package main

import (
	"log"
	"net/http"
	"time"

	"rif/internal/cache"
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

	// Repositories
	nodeRepo := repository.NewNodeRepository(db)
	termRepo := repository.NewTermRepository(db)
	classifierRepo := repository.NewClassifierRepository(db)
	commentRepo := repository.NewCommentRepository(db)

	// Services
	nodeService := service.NewNodeService(nodeRepo)
	taxonomyService := service.NewTaxonomyService(termRepo, classifierRepo)
	authService := service.NewAuthService(db)

	// Cache
	pagesCache := cache.NewPagesCache(1000, 5*time.Minute)

	// Renderer
	rnd := renderer.New(nodeService, taxonomyService, authService)

	// Handlers & Middleware
	handler := handlers.New(nodeService, taxonomyService, authService, rnd)
	mw := middleware.New(authService, commentRepo, pagesCache)

	// Router
	r := router.New(handler, mw)

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}
}
