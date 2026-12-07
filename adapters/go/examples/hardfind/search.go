// Package hardfind is a synthetic, read-only pilot, not a production integration.
package hardfind

import (
	_ "embed"
	"fmt"
	web "github.com/nulang-org/nulang-web/adapters/go"
	"net/http"
	"strings"
)

//go:embed static/htmx.js
var htmxJS []byte

//go:embed static/syntyr.css
var syntyrCSS []byte

type Listing struct {
	Title string
	Price int64
}
type result struct{ Title, Price string }

func New(fixtures []Listing) http.Handler {
	assets := web.NewAssets()
	js, err := assets.Add("htmx.js", htmxJS)
	if err != nil {
		panic(err)
	}
	css, err := assets.Add("syntyr.css", syntyrCSS)
	if err != nil {
		panic(err)
	}
	items := append([]Listing(nil), fixtures...)
	component, err := web.ParseComponent[[]result]("results", `<section id="results">{{range .}}<article><h2>{{.Title}}</h2><p>R$ {{.Price}}</p></article>{{else}}<p>No results</p>{{end}}</section>`)
	if err != nil {
		panic(err)
	}
	layout, err := web.ParseComponent[web.LayoutData]("page", `<!DOCTYPE html><html lang="en"><head><title>Hard Find pilot</title><meta name="htmx-config" content='{"allowEval":false,"allowScriptTags":false,"includeIndicatorStyles":false}'><link rel="stylesheet" href="`+css+`"><script defer src="`+js+`"></script></head><body class="syn-root"><main><form action="/search" method="get" hx-get="/search" hx-target="#results" hx-swap="outerHTML"><label>Search <input name="q" maxlength="100"></label><button>Search</button></form>{{.Body}}</main></body></html>`)
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/assets/", assets)
	mux.HandleFunc("GET /search", func(w http.ResponseWriter, r *http.Request) {
		q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
		if len(q) > 100 {
			http.Error(w, "Query too long", 400)
			return
		}
		results := []result{}
		for _, item := range items {
			if item.Price > 0 && strings.Contains(strings.ToLower(item.Title), q) {
				results = append(results, result{item.Title, fmt.Sprintf("%d,%02d", item.Price/100, item.Price%100)})
			}
			if len(results) >= 50 {
				break
			}
		}
		fragment, e := component.HTML(results)
		if e != nil {
			http.Error(w, "Render failed", 500)
			return
		}
		if web.IsFragment(r) {
			web.Render(w, r, 200, nil, func(w http.ResponseWriter) { fmt.Fprint(w, fragment) })
			return
		}
		page, e := layout.HTML(web.LayoutData{Body: fragment})
		if e != nil {
			http.Error(w, "Render failed", 500)
			return
		}
		web.Render(w, r, 200, func(w http.ResponseWriter) { fmt.Fprint(w, page) }, func(w http.ResponseWriter) { fmt.Fprint(w, fragment) })
	})
	return web.SecurityHeaders(mux)
}
