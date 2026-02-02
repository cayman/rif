package cache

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

type PagesCache struct {
	store otter.Cache[string, pageResponse]
}

func NewPagesCache(capacity int, ttl time.Duration) *PagesCache {
	cache, err := otter.MustBuilder[string, pageResponse](capacity).
		WithTTL(ttl).
		Build()

	if err != nil {
		log.Fatal("Failed to initialize cache: ", err)
	}

	return &PagesCache{store: cache}
}

// GetResponse returns the cached response parts (header, body).
func (c *PagesCache) GetResponse(key string) (http.Header, []byte, bool) {
	cached, ok := c.store.Get(key)
	if !ok {
		return nil, nil, false
	}
	return cached.Header, cached.Body, true
}

// SetResponse stores the response parts in cache.
func (c *PagesCache) SetResponse(key string, header http.Header, body []byte) {
	c.store.Set(key, pageResponse{
		Body:   body,
		Header: header,
	})
}
