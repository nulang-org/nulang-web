package web

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAction(t *testing.T) {
	for _, tc := range []struct {
		method, body string
		allowed      bool
		want         int
	}{
		{"POST", "name=ok", true, 204}, {"GET", "name=ok", true, 405}, {"POST", "name=ok", false, 403}, {"POST", "name=", true, 422}, {"POST", "name=" + strings.Repeat("x", 100), true, 413},
	} {
		called := false
		a := Action[string]{MaxBytes: 32, Authorize: func(r *http.Request) bool { return tc.allowed }, Decode: func(r *http.Request) (string, error) { return r.PostForm.Get("name"), nil }, Validate: func(s string) error {
			if s == "" {
				return errors.New("required")
			}
			return nil
		}, Execute: func(w http.ResponseWriter, r *http.Request, s string) { called = true; w.WriteHeader(204) }}
		r := httptest.NewRequest(tc.method, "/", strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != tc.want || called != (tc.want == 204) {
			t.Fatalf("%+v got %d called %v", tc, w.Code, called)
		}
	}
}
func TestActionFailsClosed(t *testing.T) {
	a := Action[string]{}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest("POST", "/", nil))
	if w.Code != 500 {
		t.Fatal(w.Code)
	}
}
