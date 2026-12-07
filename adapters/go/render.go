// Package web provides HTTP interoperability helpers, not a compiler or authorization authority.
package web

import "net/http"

// Render selects the HTML representation and defaults to private, non-cacheable responses.
// Callers own authentication, authorization and safe HTML generation.
func Render(w http.ResponseWriter, r *http.Request, status int, page, fragment func(http.ResponseWriter)) {
	h := w.Header()
	h.Add("Vary", "HX-Request")
	h.Add("Vary", "HX-History-Restore-Request")
	h.Set("Cache-Control", "private, no-store")
	h.Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if IsFragment(r) {
		fragment(w)
		return
	}
	page(w)
}

// IsFragment reports whether a request needs only the fragment representation.
func IsFragment(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true" && r.Header.Get("HX-History-Restore-Request") != "true"
}
