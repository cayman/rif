package middleware

import (
	"net/http"
	"strings"
)

// CleanIP middleware
func (m *Middleware) CleanIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr
		// Strip port
		if idx := strings.LastIndex(ip, ":"); idx != -1 {
			ip = ip[:idx]
		}

		if ip == "127.0.0.1" || ip == "::1" {
			next.ServeHTTP(w, r)
			return
		}

		// Check spam count
		// count, _ := m.CommentRepo.CountCommentsSpam(ip)
		// if count > 3 {
		// 	http.Error(w, "Access denied", http.StatusForbidden)
		// 	return
		// }

		next.ServeHTTP(w, r)
	})
}
