package web

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAssets(t *testing.T) {
	a := NewAssets()
	path, err := a.Add("app.css", []byte("body{}"))
	if err != nil || !strings.HasPrefix(path, "/assets/") {
		t.Fatal(path, err)
	}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	if w.Code != 200 || w.Body.String() != "body{}" || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Fatal(w.Code, w.Body.String())
	}
	tag := w.Header().Get("ETag")
	r := httptest.NewRequest("GET", path, nil)
	r.Header.Set("If-None-Match", tag)
	w = httptest.NewRecorder()
	a.ServeHTTP(w, r)
	if tag == "" || w.Code != 304 {
		t.Fatal(tag, w.Code)
	}
	if _, err = a.Add("../secret.css", nil); err == nil {
		t.Fatal("unsafe name")
	}
}
