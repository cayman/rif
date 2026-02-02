package middleware

import (
	"log"
	"net/http"
	"rif/internal/cache"
	"rif/internal/consts/keys"
)

// CachePage middleware caches GET requests for guests
func (m *Middleware) CachePage() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// If cache is disabled or request is not cacheable
			if m.PagesCache == nil || r.Method != http.MethodGet || r.Context().Value(keys.UserID) != nil {
				next.ServeHTTP(w, r)
				return
			}

			cacheKey := r.URL.String()

			// Try to serve from cache
			if header, body, ok := m.PagesCache.GetResponse(cacheKey); ok {
				for key, values := range header {
					for _, value := range values {
						w.Header().Add(key, value)
					}
				}
				w.WriteHeader(http.StatusOK)
				if _, err := w.Write(body); err != nil {
					log.Printf("Failed to write cached response: %v", err)
				}
				return
			}

			// Record response
			recorder := &cache.ResponseRecorder{
				ResponseWriter: w,
			}

			next.ServeHTTP(recorder, r)

			// Save to cache only if OK
			if recorder.StatusCode == http.StatusOK {
				m.PagesCache.SetResponse(
					cacheKey,
					recorder.Header().Clone(),
					recorder.Body.Bytes(),
				)
			}
		})
	}
}
