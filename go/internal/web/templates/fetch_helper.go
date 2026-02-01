package templates

import (
	"html/template"
	"log"
	"rif/internal/consts/roles"
	"rif/internal/models"
	"rif/internal/service"
	"strings"
)

// GetFetchFuncMap returns UI fetch functions
func GetFetchFuncMap(nodeService *service.NodeService, taxonomyService *service.TaxonomyService, authService *service.AuthService) template.FuncMap {

	fetchMenu := func(userID interface{}) []models.Classifier {
		role := roles.Guest
		if userID != nil {
			if id, ok := userID.(int64); ok {
				user, err := authService.GetUser(id)
				if err == nil {
					role = user.Role
				}
			}
		}
		classifiers, err := taxonomyService.GetClassifiersByRole(role)
		if err != nil {
			log.Printf("Error fetching menu: %v", err)
			return nil
		}
		return classifiers
	}

	fetchHeads := func() []models.Term {
		heads, err := taxonomyService.GetTerms(models.ClassifierHeadID)
		if err != nil {
			log.Printf("Error fetching heads: %v", err)
			return nil
		}
		for i := range heads {
			if heads[i].Desc == "" {
				heads[i].Desc = heads[i].Name
			}
		}
		return heads
	}

	fetchTags := func() []models.Term {
		tags, err := taxonomyService.GetTermsWithCloud(models.ClassifierTagID)
		if err != nil {
			log.Printf("Error fetching tags: %v", err)
			return nil
		}
		return tags
	}

	fetchRandom := func() *models.Node {
		node, err := nodeService.GetRandomNode()
		if err != nil {
			log.Printf("Error fetching random node: %v", err)
			return nil
		}
		return node
	}

	fetchStats := func() map[string]int64 {
		stats, err := nodeService.GetStats()
		if err != nil {
			log.Printf("Error fetching stats: %v", err)
			return nil
		}
		return stats
	}

	fetchHeaderNode := func() *models.Node {
		node, err := nodeService.GetRandomNode()
		if err != nil {
			log.Printf("Error fetching header node: %v", err)
			return nil
		}

		// Limit text to 4 lines
		lines := strings.Split(node.Text, "\n")
		if len(lines) > 4 {
			node.Text = strings.Join(lines[:4], "\n") + "..."
		}

		return node
	}

	return template.FuncMap{
		"fetchMenu":       fetchMenu,
		"fetchHeads":      fetchHeads,
		"fetchTags":       fetchTags,
		"fetchRandom":     fetchRandom,
		"fetchStats":      fetchStats,
		"fetchHeaderNode": fetchHeaderNode,
	}
}
