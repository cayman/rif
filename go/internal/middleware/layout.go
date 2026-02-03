package middleware

import (
	"context"
	"log"
	"net/http"
	"rif/internal/consts/keys"
	"rif/internal/consts/roles"
	"rif/internal/models"
)

// LayoutMiddleware loads common data for the layout
func (m *Middleware) LayoutMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only for GET requests
		if r.Method != http.MethodGet {
			next.ServeHTTP(w, r)
			return
		}

		ctx := r.Context()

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
			ctx = context.WithValue(ctx, keys.Menu, menu)
		} else {
			log.Printf("Error loading menu: %v", err)
		}

		// 2. Heads
		if heads, err := m.TaxonomyService.GetTerms(models.ClassifierHeadID); err == nil {
			for i := range heads {
				if heads[i].Desc == "" {
					heads[i].Desc = heads[i].Name
				}
			}
			ctx = context.WithValue(ctx, keys.Heads, heads)
		} else {
			log.Printf("Error loading heads: %v", err)
		}

		// 3. Tags
		if tags, err := m.TaxonomyService.GetTermsWithCloud(models.ClassifierTagID); err == nil {
			ctx = context.WithValue(ctx, keys.Tags, tags)
		} else {
			log.Printf("Error loading tags: %v", err)
		}

		// 4. Stats
		if stats, err := m.NodeService.GetStats(); err == nil {
			ctx = context.WithValue(ctx, keys.Stats, stats)
		} else {
			log.Printf("Error loading stats: %v", err)
		}

		// 5. Random Node
		if randomNode, err := m.NodeService.GetRandomNode(); err == nil {
			ctx = context.WithValue(ctx, keys.RandomNode, randomNode)
		} else {
			log.Printf("Error loading random node: %v", err)
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
