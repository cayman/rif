package middleware

import (
	"context"
	"net/http"
)

// AuthMiddleware checks for session cookie
func (m *Middleware) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("user_session")
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}

		// In a real app, validate session token.
		ctx := context.WithValue(r.Context(), "user_id", cookie.Value)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireAuth middleware
func (m *Middleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value("user_id")
		if userID == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}
