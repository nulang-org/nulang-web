package hardfind

import (
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestLocalAssets(t *testing.T) {
	h := New(nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/search", nil))
	paths := regexp.MustCompile("/assets/[a-f0-9]{64}/[a-zA-Z0-9_.-]+").FindAllString(w.Body.String(), -1)
	if len(paths) != 2 {
		t.Fatal(paths)
	}
	for _, p := range paths {
		w = httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		if w.Code != 200 || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
			t.Fatal(p, w.Code)
		}
	}
}
