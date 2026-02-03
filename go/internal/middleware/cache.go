package middleware

import (
	"net/http"
	"rif/internal/cache"
	"rif/internal/consts/keys"
	"rif/internal/web"
)

// CachePage middleware caches GET requests for guests
func (m *Middleware) CachePage(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// If cache is disabled or request is not cacheable
		if m.CacheService == nil || r.Method != http.MethodGet || r.Context().Value(keys.UserID) != nil {
			next.ServeHTTP(w, r)
			return
		}

		requestURL := r.URL.String()
		recorder := cache.NewResponseRecorder(w)

		// Try to serve from cache
		if header, body, ok := m.CacheService.Find(requestURL); ok {
			recorder.Header().Set(web.HeaderXCache, web.CacheHit) // Set header before writing response
			recorder.WriteResponse(header, body)
			return
		}

		// If not in cache, proceed with handler using our recorder (recorder)
		next.ServeHTTP(recorder, r)

		// Save to cache only if OK
		if recorder.StatusCode == http.StatusOK {
			m.CacheService.Save(
				requestURL,
				recorder.Header().Clone(),
				recorder.Body.Bytes(),
			)
		}
	})
}
