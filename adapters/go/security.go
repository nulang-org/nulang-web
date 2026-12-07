package web

import (
	"fmt"
	"net/http"
	"net/url"
)

// OriginGuard requires a configured exact origin for unsafe browser requests.
// It is a strict origin check, not identity, tenant authorization or a CSRF token.
// Deployments must not derive the configured origin from untrusted proxy headers.
func OriginGuard(origin string, next http.Handler) (http.Handler, error) {
	u, err := url.Parse(origin)
	if err != nil || u == nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || next == nil || u.String() != origin {
		return nil, fmt.Errorf("invalid configured origin or handler")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET", "HEAD", "OPTIONS":
			next.ServeHTTP(w, r)
			return
		}
		origins := r.Header.Values("Origin")
		if len(origins) != 1 || origins[0] != origin || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			w.Header().Set("Cache-Control", "private, no-store")
			http.Error(w, "Forbidden", 403)
			return
		}
		next.ServeHTTP(w, r)
	}), nil
}

// SecurityHeaders supplies a restrictive baseline for HTML-first applications.
// Inline scripts and styles are intentionally disallowed.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}
