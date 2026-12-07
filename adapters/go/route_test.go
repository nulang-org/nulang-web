package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type itemParams struct{ ID string }

func TestTypedRoute(t *testing.T) {
	route := Route[itemParams]{Pattern: "GET /items/{id}", Decode: func(r *http.Request) (itemParams, error) { return itemParams{r.PathValue("id")}, nil }, Encode: func(p itemParams) map[string]string { return map[string]string{"id": p.ID} }}
	mux := http.NewServeMux()
	route.Register(mux, func(w http.ResponseWriter, r *http.Request, p itemParams) { w.Write([]byte(p.ID)) })
	path, err := route.URL(itemParams{"a/b ?"})
	if err != nil || path != "/items/a%2Fb%20%3F" {
		t.Fatalf("%s %v", path, err)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	if w.Code != 200 || w.Body.String() != "a/b ?" {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if _, err := route.URL(itemParams{""}); err == nil {
		t.Fatal("empty segment accepted")
	}
}
