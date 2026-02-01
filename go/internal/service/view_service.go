package service

import (
	"rif/internal/consts/roles"
	"rif/internal/dto"
	"rif/internal/models"
)

type ViewService struct {
	NodeService     *NodeService
	TaxonomyService *TaxonomyService
	AuthService     *AuthService
}

func NewViewService(nodeService *NodeService, taxonomyService *TaxonomyService, authService *AuthService) *ViewService {
	return &ViewService{
		NodeService:     nodeService,
		TaxonomyService: taxonomyService,
		AuthService:     authService,
	}
}

func (s *ViewService) GetCommonData(userID interface{}) dto.PageData {
	var data dto.PageData
	data.User = userID

	role := roles.Guest
	if userID != nil {
		if id, ok := userID.(int64); ok {
			user, err := s.AuthService.GetUser(id)
			if err == nil {
				role = user.Role
			}
		}
	}

	// 1. Menu Data
	classifiers, _ := s.TaxonomyService.GetClassifiersByRole(role)
	data.Classifiers = classifiers

	// 2. Sidebar Data
	heads, _ := s.TaxonomyService.GetTerms(models.ClassifierHeadID)
	// Ensure Desc is populated for display
	for i := range heads {
		if heads[i].Desc == "" {
			heads[i].Desc = heads[i].Name
		}
	}
	data.Heads = heads

	tags, _ := s.TaxonomyService.GetTermsWithCloud(models.ClassifierTagID)
	data.Tags = tags

	randomNode, _ := s.NodeService.GetRandomNode()
	data.RandomNode = randomNode

	stats, _ := s.NodeService.GetStats()
	data.Stats = stats

	// 3. Header Data
	headerNode, _ := s.NodeService.GetRandomNode()
	data.HeaderNode = headerNode

	return data
}
