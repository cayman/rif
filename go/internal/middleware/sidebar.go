package middleware

import (
	"context"
	"log"
	"net/http"
	"rif/internal/consts/keys"
	"rif/internal/dto"
	"rif/internal/models"
)

// LoadSidebar loads data for the sidebar
func (m *Middleware) LoadSidebar(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			next.ServeHTTP(w, r)
			return
		}

		ctx := r.Context()
		data := &dto.SidebarData{}

		// 1. Heads
		if heads, err := m.TaxonomyService.GetTerms(models.ClassifierHeadID); err == nil {
			for i := range heads {
				if heads[i].Desc == "" {
					heads[i].Desc = heads[i].Name
				}
			}
			data.Heads = heads
		} else {
			log.Printf("Error loading heads: %v", err)
		}

		// 2. Tags
		if tags, err := m.TaxonomyService.GetTermsWithCloud(models.ClassifierTagID); err == nil {
			data.Tags = tags
		} else {
			log.Printf("Error loading tags: %v", err)
		}

		// 3. Stats
		if stats, err := m.NodeService.GetStats(); err == nil {
			data.Stats = stats
		} else {
			log.Printf("Error loading stats: %v", err)
		}

		// 4. Random Node
		if randomNode, err := m.NodeService.GetRandomNode(); err == nil {
			data.RandomNode = randomNode
		} else {
			log.Printf("Error loading random node: %v", err)
		}

		ctx = context.WithValue(ctx, keys.Sidebar, data)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
