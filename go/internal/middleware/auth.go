package middleware

import (
	"context"
	"net/http"
	"rif/internal/consts/keys"
	"rif/internal/web/urls"
)

// AuthMiddleware checks for session cookie
func (m *Middleware) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(keys.SessionCookieName)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}

		// In a real app, validate session token.
		ctx := context.WithValue(r.Context(), keys.UserID, cookie.Value)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireAuth middleware
func (m *Middleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value(keys.UserID)
		if userID == nil {
			http.Redirect(w, r, urls.Login(), http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}
