package web

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// Route adapts typed application parameters to the standard Go ServeMux.
// It does not define compiler routing semantics or grant authorization.
type Route[P any] struct {
	Pattern string
	Decode  func(*http.Request) (P, error)
	Encode  func(P) map[string]string
}

func (r Route[P]) Register(mux *http.ServeMux, handler func(http.ResponseWriter, *http.Request, P)) {
	mux.HandleFunc(r.Pattern, func(w http.ResponseWriter, req *http.Request) {
		p, err := r.Decode(req)
		if err != nil {
			http.Error(w, "Invalid route parameters", http.StatusBadRequest)
			return
		}
		handler(w, req, p)
	})
}

// URL supports exact paths and single-segment named wildcards only.
func (r Route[P]) URL(p P) (string, error) {
	_, path, ok := strings.Cut(r.Pattern, " ")
	if !ok {
		path = r.Pattern
	}
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") {
		return "", fmt.Errorf("invalid route path")
	}
	values := r.Encode(p)
	parts := strings.Split(path, "/")
	for i, s := range parts {
		if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") {
			key := s[1 : len(s)-1]
			v, ok := values[key]
			if !ok || v == "" || v == "." || v == ".." || strings.Contains(key, "...") || key == "$" {
				return "", fmt.Errorf("invalid route parameter %q", key)
			}
			parts[i] = url.PathEscape(v)
		} else if strings.ContainsAny(s, "{}?#%\\") || s == "." || s == ".." {
			return "", fmt.Errorf("unsupported route segment")
		}
	}
	return strings.Join(parts, "/"), nil
}
