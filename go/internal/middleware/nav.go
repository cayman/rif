package middleware

import (
	"context"
	"log"
	"net/http"
	"rif/internal/consts/keys"
	"rif/internal/consts/roles"
)

// LoadNav loads data for the top navigation (Nav, HeaderNode)
func (m *Middleware) LoadNav(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			next.ServeHTTP(w, r)
			return
		}

		ctx := r.Context()

		// 1. Nav (Menu)
		role := roles.Guest
		if userID := ctx.Value(keys.UserID); userID != nil {
			if id, ok := userID.(int64); ok {
				user, err := m.AuthService.GetUser(id)
				if err == nil {
					role = user.Role
				}
			}
		}
		if nav, err := m.TaxonomyService.GetClassifiersByRole(role); err == nil {
			ctx = context.WithValue(ctx, keys.Nav, nav)
		} else {
			log.Printf("Error loading nav: %v", err)
		}

		// 2. Header Node (Random)
		if headerNode, err := m.NodeService.GetRandomNode(); err == nil {
			ctx = context.WithValue(ctx, keys.HeaderNode, headerNode)
		} else {
			log.Printf("Error loading header node: %v", err)
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
