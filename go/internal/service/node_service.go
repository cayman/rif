package service

import (
	"rif/internal/consts"
	"rif/internal/models"
	"rif/internal/repository"
	"time"
)

type NodeService struct {
	Repo *repository.NodeRepository
}

func NewNodeService(repo *repository.NodeRepository) *NodeService {
	return &NodeService{Repo: repo}
}

// Helper to populate TermsMap
func (s *NodeService) populateTermsMap(node *models.Node) {
	if node.TermsMap == nil {
		node.TermsMap = make(map[string][]models.Term)
	}
	for _, term := range node.Terms {
		if term.Classifier.Code != "" {
			node.TermsMap[term.Classifier.Code] = append(node.TermsMap[term.Classifier.Code], term)
		}
	}
}

func (s *NodeService) GetNode(id int64) (*models.Node, error) {
	node, err := s.Repo.FindByID(id)
	if err == nil {
		s.populateTermsMap(node)
	}
	return node, err
}

func (s *NodeService) GetNodesLast(terms []int64, count int) ([]models.Node, error) {
	nodes, err := s.Repo.FindLastByTerms(terms, count)
	if err == nil {
		for i := range nodes {
			s.populateTermsMap(&nodes[i])
		}
	}
	return nodes, err
}

func (s *NodeService) GetNodesPaginated(terms []int64, page, limit int) ([]models.Node, int64, error) {
	nodes, total, err := s.Repo.FindByTermsPaginated(terms, page, limit)
	if err == nil {
		for i := range nodes {
			s.populateTermsMap(&nodes[i])
		}
	}
	return nodes, total, err
}

func (s *NodeService) SearchNodes(query string, page, limit int) ([]models.Node, int64, error) {
	nodes, total, err := s.Repo.SearchNodes(query, page, limit)
	if err == nil {
		for i := range nodes {
			s.populateTermsMap(&nodes[i])
		}
	}
	return nodes, total, err
}

func (s *NodeService) GetNextNode(date time.Time, termID int64) (*models.Node, error) {
	return s.Repo.FindNext(date, termID)
}

func (s *NodeService) GetPrevNode(date time.Time, termID int64) (*models.Node, error) {
	return s.Repo.FindPrev(date, termID)
}

func (s *NodeService) CreateNode(node *models.Node) error {
	node.Date = time.Now()
	return s.Repo.Create(node)
}

func (s *NodeService) UpdateNode(node *models.Node) error {
	return s.Repo.Update(node)
}

func (s *NodeService) DeleteNode(id int64) error {
	return s.Repo.Delete(id)
}

func (s *NodeService) SaveNodeTerms(nodeID int64, termIDs []int64) error {
	return s.Repo.SaveTerms(nodeID, termIDs)
}

func (s *NodeService) GetRandomNode() (*models.Node, error) {
	node, err := s.Repo.FindRandomByType(consts.NodeTypeVerse) // Use constant
	if err == nil {
		s.populateTermsMap(node)
	}
	return node, err
}

func (s *NodeService) GetStats() (map[string]int64, error) {
	return s.Repo.CountByType(consts.NodeTypeVerse) // Use constant
}
