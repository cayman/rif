package middleware

import (
	"net/http"
	"rif/internal/consts/domains"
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

		if ip == domains.IPLocalhostIPv4 || ip == domains.IPLocalhostIPv6 {
			next.ServeHTTP(w, r)
			return
		}

		next.ServeHTTP(w, r)
	})
}
