package web

import (
	"errors"
	"mime"
	"net/http"
)

// Action handles bounded URL-encoded POST forms. Authorize must enforce the
// application's identity, tenant, permission and CSRF policy before decoding.
type Action[T any] struct {
	MaxBytes  int64
	Authorize func(*http.Request) bool
	Decode    func(*http.Request) (T, error)
	Validate  func(T) error
	Execute   func(http.ResponseWriter, *http.Request, T)
}

func (a Action[T]) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "Method not allowed", 405)
		return
	}
	if a.MaxBytes <= 0 || a.Authorize == nil || a.Decode == nil || a.Validate == nil || a.Execute == nil {
		http.Error(w, "Action unavailable", 500)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, a.MaxBytes)
	if !a.Authorize(r) {
		http.Error(w, "Forbidden", 403)
		return
	}
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/x-www-form-urlencoded" {
		http.Error(w, "Unsupported media type", 415)
		return
	}
	if err := r.ParseForm(); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "Request too large", 413)
		} else {
			http.Error(w, "Invalid form", 400)
		}
		return
	}
	value, err := a.Decode(r)
	if err != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
	if a.Validate(value) != nil {
		http.Error(w, "Validation failed", 422)
		return
	}
	a.Execute(w, r, value)
}
