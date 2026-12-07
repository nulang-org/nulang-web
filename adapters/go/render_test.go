package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRepresentation(t *testing.T) {
	for _, tc := range []struct{ hx, restore, want string }{
		{"", "", "page"}, {"true", "", "fragment"}, {"true", "true", "page"}, {"false", "", "page"},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("HX-Request", tc.hx)
		r.Header.Set("HX-History-Restore-Request", tc.restore)
		w := httptest.NewRecorder()
		Render(w, r, 200, func(w http.ResponseWriter) { w.Write([]byte("page")) }, func(w http.ResponseWriter) { w.Write([]byte("fragment")) })
		if w.Body.String() != tc.want {
			t.Fatalf("%+v: got %s", tc, w.Body.String())
		}
		if w.Header().Get("Cache-Control") != "private, no-store" {
			t.Fatal("unsafe cache policy")
		}
		vary := strings.Join(w.Header().Values("Vary"), ",")
		for _, key := range []string{"HX-Request", "HX-History-Restore-Request"} {
			if !strings.Contains(vary, key) {
				t.Fatal("missing vary", key)
			}
		}
	}
}
