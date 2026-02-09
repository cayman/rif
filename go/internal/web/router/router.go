package router

import (
	"net/http"
	"os"
	"path/filepath"

	"rif/internal/handlers"
	appMiddleware "rif/internal/middleware"
	"rif/internal/web"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func New(handler *handlers.Handler, mw *appMiddleware.Middleware) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(mw.CleanIP)
	r.Use(mw.Auth)

	// Layout middlewares
	r.Use(mw.LoadNav)     // Nav + Header Node
	r.Use(mw.LoadSidebar) // Sidebar data

	// Cache middleware for guests
	cache := mw.CachePage

	r.With(cache).Get(web.PathHome, handler.Index)
	r.Get(web.PathFeed, handler.Feed) // Feed usually not cached or cached differently
	r.With(cache).Get(web.PathSearch, handler.Search)

	r.Get(web.PathLogin, handler.Login)
	r.Post(web.PathLogin, handler.Login)
	r.Get(web.PathLogout, handler.Logout)

	r.With(cache).Get(web.RouteTermView, handler.TermView)
	r.With(cache).Get(web.RouteClassifierView, handler.ClassifierView)

	r.Route(web.RouteNodeGroup, func(r chi.Router) {
		r.With(cache).Get(web.RouteNodeDetail, handler.NodeDetail)
		r.Post(web.RouteNodeComment, handler.AddComment)

		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(mw.RequireAuth)
			r.Get(web.RouteNodeAdd, handler.NodeCreate)
			r.Post(web.RouteNodeAdd, handler.NodeCreate)
			r.Get(web.RouteNodeEdit, handler.NodeEdit)
			r.Post(web.RouteNodeEdit, handler.NodeEdit)
			r.Get(web.RouteNodeDelete, handler.NodeDelete)
		})
	})

	// Static files
	workDir, _ := os.Getwd()
	publicDir := filepath.Join(workDir, web.StaticDir)

	for _, dir := range web.StaticSubDirs {
		fileServer(r, "/"+dir, http.Dir(filepath.Join(publicDir, dir)))
	}

	return r
}
