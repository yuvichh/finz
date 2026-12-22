package auth

import (
	"crypto/subtle"
	"net/http"
	"strings"
)

func Middleware(token string, skip func(*http.Request) bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if skip != nil && skip(r) {
				next.ServeHTTP(w, r)
				return
			}
			got := bearer(r.Header.Get("Authorization"))
			if got == "" || subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"title":"Unauthorized","status":401,"detail":"missing or invalid bearer token"}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func bearer(h string) string {
	if h == "" {
		return ""
	}
	const p = "Bearer "
	if len(h) > len(p) && strings.EqualFold(h[:len(p)], p) {
		return strings.TrimSpace(h[len(p):])
	}
	return ""
}

func SkipPublic(r *http.Request) bool {
	p := r.URL.Path
	switch {
	case p == "/healthz":
		return true
	case p == "/docs" || strings.HasPrefix(p, "/docs/"):
		return true
	case strings.HasPrefix(p, "/openapi"):
		return true
	case strings.HasPrefix(p, "/schemas"):
		return true
	default:
		return false
	}
}
