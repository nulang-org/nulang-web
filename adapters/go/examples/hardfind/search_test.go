package hardfind

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSearch(t *testing.T) {
	h := New([]Listing{{Title: "ThinkPad <script>", Price: 12345}, {Title: "Other", Price: 100}})
	for _, hx := range []string{"", "true"} {
		r := httptest.NewRequest("GET", "/search?q=thinkpad", nil)
		r.Header.Set("HX-Request", hx)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		s := w.Body.String()
		if w.Code != 200 || !strings.Contains(s, "ThinkPad &lt;script&gt;") || !strings.Contains(s, "123,45") || strings.Contains(s, "Other") || strings.Contains(s, "<script>") || strings.Contains(s, "<!DOCTYPE html>") != (hx == "") {
			t.Fatal(w.Code, s)
		}
	}
}
