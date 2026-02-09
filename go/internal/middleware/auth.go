package middleware

import (
	"context"
	"net/http"
	"rif/internal/consts/keys"
	"rif/internal/web"
)

// Auth checks for session cookie
func (m *Middleware) Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(keys.SessionCookieName)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}

		// Validate signed session
		uid, err := m.AuthService.ValidateSession(cookie.Value)
		if err != nil {
			// Invalid session (tampered or expired)
			next.ServeHTTP(w, r)
			return
		}

		ctx := context.WithValue(r.Context(), keys.UserID, uid)

		// Load User object
		if user, err := m.AuthService.GetUser(uid); err == nil {
			ctx = context.WithValue(ctx, keys.User, user)
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireAuth middleware
func (m *Middleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value(keys.UserID)
		if userID == nil {
			http.Redirect(w, r, web.PathLogin, http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}
