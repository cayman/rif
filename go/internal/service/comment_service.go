package service

import (
	"errors"
	"log"
	"rif/internal/models"
	"rif/internal/repository"
	"time"

	"github.com/maypok86/otter"
)

type CommentService struct {
	Repo      *repository.CommentRepository
	rateLimit otter.Cache[string, int] // IP -> Count
}

func NewCommentService(repo *repository.CommentRepository) *CommentService {
	// Cache for rate limiting: 1000 IPs, TTL 1 minute
	cache, err := otter.MustBuilder[string, int](1000).
		WithTTL(1 * time.Minute).
		Build()

	if err != nil {
		log.Fatal("Failed to initialize rate limit cache: ", err)
	}

	return &CommentService{
		Repo:      repo,
		rateLimit: cache,
	}
}

func (s *CommentService) AddComment(nodeID int64, name, text, ip string) error {
	if name == "" || text == "" {
		return errors.New("name and text are required")
	}

	// Rate Limiting: Max 1 comment per minute per IP
	if s.rateLimit.Has(ip) {
		return errors.New("too many comments, please wait a minute")
	}

	comment := &models.Comment{
		NodeID: nodeID,
		Name:   name,
		Text:   text,
		Date:   time.Now(),
		IP:     ip,
		Level:  0, // Default level
	}

	if err := s.Repo.Create(comment); err != nil {
		return err
	}

	// Record IP in cache
	s.rateLimit.Set(ip, 1)
	return nil
}

func (s *CommentService) GetComments(nodeID int64) ([]models.Comment, error) {
	return s.Repo.GetByNodeID(nodeID)
}
