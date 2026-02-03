package middleware

import (
	"context"
	"log"
	"net/http"
	"rif/internal/consts/keys"
	"rif/internal/models"
)

// LoadSidebar loads data for the sidebar (Heads, Tags, Stats, RandomNode)
func (m *Middleware) LoadSidebar(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			next.ServeHTTP(w, r)
			return
		}

		ctx := r.Context()

		// 1. Heads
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

		// 2. Tags
		if tags, err := m.TaxonomyService.GetTermsWithCloud(models.ClassifierTagID); err == nil {
			ctx = context.WithValue(ctx, keys.Tags, tags)
		} else {
			log.Printf("Error loading tags: %v", err)
		}

		// 3. Stats
		if stats, err := m.NodeService.GetStats(); err == nil {
			ctx = context.WithValue(ctx, keys.Stats, stats)
		} else {
			log.Printf("Error loading stats: %v", err)
		}

		// 4. Random Node (Sidebar)
		if randomNode, err := m.NodeService.GetRandomNode(); err == nil {
			ctx = context.WithValue(ctx, keys.RandomNode, randomNode)
		} else {
			log.Printf("Error loading random node: %v", err)
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
