package cache

import (
	"log"
	"net/http"
	"time"

	"github.com/maypok86/otter"
)

type responseContent struct {
	Body   []byte
	Header http.Header
}

type PagesCache struct {
	store otter.Cache[string, responseContent]
}

func NewPagesCache(capacity int, ttl time.Duration) *PagesCache {
	cache, err := otter.MustBuilder[string, responseContent](capacity).
		WithTTL(ttl).
		Build()

	if err != nil {
		log.Fatal("Failed to initialize cache: ", err)
	}

	return &PagesCache{store: cache}
}

// Find returns the cached response parts (header, body).
func (c *PagesCache) Find(key string) (http.Header, []byte, bool) {
	cached, ok := c.store.Get(key)
	if !ok {
		return nil, nil, false
	}
	return cached.Header, cached.Body, true
}

// Save stores the response parts in cache.
func (c *PagesCache) Save(key string, header http.Header, body []byte) {
	c.store.Set(key, responseContent{
		Body:   body,
		Header: header,
	})
}
