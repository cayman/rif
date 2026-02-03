package service

import (
	"log"
	"net/http"
	"time"

	"github.com/maypok86/otter"
)

type pageResponse struct {
	Body   []byte
	Header http.Header
}

type CacheService struct {
	store otter.Cache[string, pageResponse]
}

func NewCacheService(capacity int, ttl time.Duration) *CacheService {
	cache, err := otter.MustBuilder[string, pageResponse](capacity).
		WithTTL(ttl).
		Build()

	if err != nil {
		log.Fatal("Failed to initialize cache: ", err)
	}

	return &CacheService{store: cache}
}

// Find returns the cached response parts (header, body).
func (s *CacheService) Find(key string) (http.Header, []byte, bool) {
	cached, ok := s.store.Get(key)
	if !ok {
		return nil, nil, false
	}
	return cached.Header, cached.Body, true
}

// Save stores the response parts in cache.
func (s *CacheService) Save(key string, header http.Header, body []byte) {
	s.store.Set(key, pageResponse{
		Body:   body,
		Header: header,
	})
}
