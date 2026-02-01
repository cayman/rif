package router

import (
	"net/http"
	"os"
	"path/filepath"

	"rif/internal/handlers"
	appMiddleware "rif/internal/middleware" // Alias for our middleware package

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware" // Standard chi middleware
)

func New(handler *handlers.Handler, mw *appMiddleware.Middleware) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(mw.CleanIP)
	r.Use(mw.AuthMiddleware)

	r.Get("/", handler.Index)
	r.Get("/feed", handler.Feed)
	r.Get("/search", handler.Search)

	r.Get("/login", handler.Login)
	r.Post("/login", handler.Login)
	r.Get("/logout", handler.Logout)

	r.Get("/term/{id}", handler.TermView)
	r.Get("/classifier/{id}", handler.ClassifierView)

	r.Route("/node", func(r chi.Router) {
		r.Get("/{id}", handler.NodeView)

		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(mw.RequireAuth)
			r.Get("/add", handler.NodeCreate)
			r.Post("/add", handler.NodeCreate)
			r.Get("/{id}/edit", handler.NodeEdit)
			r.Post("/{id}/edit", handler.NodeEdit)
			r.Get("/{id}/delete", handler.NodeDelete)
		})
	})

	// Static files
	workDir, _ := os.Getwd()
	publicDir := filepath.Join(workDir, "public")

	fileServer(r, "/css", http.Dir(filepath.Join(publicDir, "css")))
	fileServer(r, "/js", http.Dir(filepath.Join(publicDir, "js")))
	fileServer(r, "/image", http.Dir(filepath.Join(publicDir, "image")))
	fileServer(r, "/pic", http.Dir(filepath.Join(publicDir, "pic")))
	fileServer(r, "/calendar", http.Dir(filepath.Join(publicDir, "calendar")))
	fileServer(r, "/font", http.Dir(filepath.Join(publicDir, "font")))

	return r
}
