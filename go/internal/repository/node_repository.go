package repository

import (
	"math/rand"
	"rif/internal/models"
	"time"

	"gorm.io/gorm"
)

type NodeRepository struct {
	DB *gorm.DB
}

func NewNodeRepository(db *gorm.DB) *NodeRepository {
	return &NodeRepository{DB: db}
}

func (r *NodeRepository) FindByID(id int64) (*models.Node, error) {
	var node models.Node
	err := r.DB.Preload("Type").
		Preload("Terms").
		Preload("Terms.Classifier").
		Preload("Comments").
		First(&node, id).Error
	return &node, err
}

func (r *NodeRepository) FindLastByTerms(termIDs []int64, count int) ([]models.Node, error) {
	var allNodes []models.Node
	seenIDs := make(map[int64]bool)

	for _, termID := range termIDs {
		var termNodes []models.Node
		err := r.DB.Joins("JOIN node_term ON node_term.node_id = node.id").
			Where("node_term.term_id = ? AND node.hide = ?", termID, false).
			Order("node.date DESC").
			Limit(count).
			Preload("Type").
			Preload("Terms").
			Preload("Terms.Classifier").
			Find(&termNodes).Error

		if err != nil {
			continue
		}

		for _, n := range termNodes {
			if !seenIDs[n.ID] {
				allNodes = append(allNodes, n)
				seenIDs[n.ID] = true
			}
		}
	}

	return allNodes, nil
}

func (r *NodeRepository) FindByTermsPaginated(termIDs []int64, page, limit int) ([]models.Node, int64, error) {
	var nodes []models.Node
	var total int64
	offset := (page - 1) * limit

	query := r.DB.Model(&models.Node{}).
		Joins("JOIN node_term ON node_term.node_id = node.id").
		Where("node_term.term_id IN ? AND node.hide = ?", termIDs, false).
		Group("node.id")

	if err := r.DB.Table("(?) as sub", query.Select("node.id")).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.DB.Joins("JOIN node_term ON node_term.node_id = node.id").
		Where("node_term.term_id IN ? AND node.hide = ?", termIDs, false).
		Group("node.id").
		Order("node.date DESC").
		Limit(limit).
		Offset(offset).
		Preload("Type").
		Preload("Terms").
		Preload("Terms.Classifier").
		Find(&nodes).Error

	return nodes, total, err
}

func (r *NodeRepository) SearchNodes(query string, page, limit int) ([]models.Node, int64, error) {
	var nodes []models.Node
	var total int64
	offset := (page - 1) * limit

	searchQuery := "%" + query + "%"
	db := r.DB.Model(&models.Node{}).Where("hide = 0 AND (title LIKE ? OR text LIKE ?)", searchQuery, searchQuery)

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := db.Order("date DESC").
		Limit(limit).
		Offset(offset).
		Preload("Type").
		Preload("Terms").
		Preload("Terms.Classifier").
		Find(&nodes).Error

	return nodes, total, err
}

func (r *NodeRepository) FindNext(date time.Time, termID int64) (*models.Node, error) {
	var node models.Node
	query := r.DB.Joins("JOIN node_term ON node_term.node_id = node.id").
		Where("node.date < ?", date).
		Order("node.date DESC")

	if termID > 0 {
		query = query.Where("node_term.term_id = ?", termID)
	}

	err := query.First(&node).Error
	if err != nil {
		return nil, err
	}
	return &node, nil
}

func (r *NodeRepository) FindPrev(date time.Time, termID int64) (*models.Node, error) {
	var node models.Node
	query := r.DB.Joins("JOIN node_term ON node_term.node_id = node.id").
		Where("node.date > ?", date).
		Order("node.date ASC")

	if termID > 0 {
		query = query.Where("node_term.term_id = ?", termID)
	}

	err := query.First(&node).Error
	if err != nil {
		return nil, err
	}
	return &node, nil
}

func (r *NodeRepository) Create(node *models.Node) error {
	return r.DB.Create(node).Error
}

func (r *NodeRepository) Update(node *models.Node) error {
	// Use Omit("Terms") to prevent GORM from trying to update associated terms
	// which might have zero dates causing MySQL errors.
	return r.DB.Omit("Terms").Save(node).Error
}

func (r *NodeRepository) Delete(id int64) error {
	return r.DB.Delete(&models.Node{}, id).Error
}

func (r *NodeRepository) AddTermValue(nodeID int64, termID int64, value int) (int, error) {
	var nodeTerm models.NodeTerm
	err := r.DB.Where("node_id = ? AND term_id = ?", nodeID, termID).First(&nodeTerm).Error

	currentVal := 0

	if err == gorm.ErrRecordNotFound {
		nodeTerm = models.NodeTerm{
			NodeID:    nodeID,
			TermID:    termID,
			TermValue: "0",
		}
	} else if err != nil {
		return 0, err
	}

	return currentVal + value, nil
}

func (r *NodeRepository) SaveTerms(nodeID int64, termIDs []int64) error {
	err := r.DB.Where("node_id = ?", nodeID).Delete(&models.NodeTerm{}).Error
	if err != nil {
		return err
	}

	for _, tID := range termIDs {
		nt := models.NodeTerm{
			NodeID: nodeID,
			TermID: tID,
		}
		if err := r.DB.Create(&nt).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *NodeRepository) FindRandomByType(typeID int64) (*models.Node, error) {
	var count int64
	err := r.DB.Model(&models.Node{}).Where("type_id = ? AND hide = 0", typeID).Count(&count).Error
	if err != nil {
		return nil, err
	}

	if count == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	offset := rand.Int63n(count)

	var node models.Node
	err = r.DB.Where("type_id = ? AND hide = 0", typeID).
		Offset(int(offset)).
		Limit(1).
		Preload("Terms").
		Preload("Terms.Classifier").
		First(&node).Error

	return &node, err
}

func (r *NodeRepository) CountByType(typeID int64) (map[string]int64, error) {
	var total, published int64

	if err := r.DB.Model(&models.Node{}).Where("type_id = ?", typeID).Count(&total).Error; err != nil {
		return nil, err
	}
	if err := r.DB.Model(&models.Node{}).Where("type_id = ? AND hide = 0", typeID).Count(&published).Error; err != nil {
		return nil, err
	}

	return map[string]int64{
		"all":     total,
		"publish": published,
	}, nil
}
