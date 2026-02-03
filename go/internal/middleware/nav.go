package middleware

import (
	"context"
	"log"
	"net/http"
	"rif/internal/consts/keys"
	"rif/internal/consts/roles"
	"rif/internal/dto"
)

// LoadNav loads data for the top navigation
func (m *Middleware) LoadNav(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			next.ServeHTTP(w, r)
			return
		}

		ctx := r.Context()
		data := &dto.NavData{}

		// 1. Menu
		role := roles.Guest
		if userID := ctx.Value(keys.UserID); userID != nil {
			if id, ok := userID.(int64); ok {
				user, err := m.AuthService.GetUser(id)
				if err == nil {
					role = user.Role
				}
			}
		}
		if menu, err := m.TaxonomyService.GetClassifiersByRole(role); err == nil {
			data.Menu = menu
		} else {
			log.Printf("Error loading menu: %v", err)
		}

		// 2. Header Node
		if headerNode, err := m.NodeService.GetRandomNode(); err == nil {
			data.HeaderNode = headerNode
		} else {
			log.Printf("Error loading header node: %v", err)
		}

		ctx = context.WithValue(ctx, keys.Nav, data)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
