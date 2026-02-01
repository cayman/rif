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
	r.Use(mw.AuthMiddleware)

	r.Get(web.PathHome, handler.Index)
	r.Get(web.PathFeed, handler.Feed)
	r.Get(web.PathSearch, handler.Search)

	r.Get(web.PathLogin, handler.Login)
	r.Post(web.PathLogin, handler.Login)
	r.Get(web.PathLogout, handler.Logout)

	r.Get(web.RouteTermView, handler.TermView)
	r.Get(web.RouteClassifierView, handler.ClassifierView)

	r.Route(web.RouteNodeGroup, func(r chi.Router) {
		r.Get(web.RouteNodeDetail, handler.NodeDetail) // Changed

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
