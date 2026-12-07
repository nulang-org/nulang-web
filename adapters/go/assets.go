package web

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"path"
	"regexp"
	"sync"
	"time"
)

type asset struct {
	data      []byte
	tag, kind string
}
type Assets struct {
	mu      sync.RWMutex
	entries map[string]asset
}

func NewAssets() *Assets { return &Assets{entries: make(map[string]asset)} }

var assetName = regexp.MustCompile("^[a-zA-Z0-9_-]+[.][a-zA-Z0-9]+$")

// Add registers trusted public build assets only, never tenant or user content.
func (a *Assets) Add(name string, data []byte) (string, error) {
	if !assetName.MatchString(name) {
		return "", fmt.Errorf("invalid asset name")
	}
	kinds := map[string]string{".css": "text/css; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".woff2": "font/woff2", ".png": "image/png", ".webp": "image/webp"}
	kind, ok := kinds[path.Ext(name)]
	if !ok {
		return "", fmt.Errorf("unsupported asset type")
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	p := "/assets/" + digest + "/" + name
	a.mu.Lock()
	defer a.mu.Unlock()
	a.entries[p] = asset{append([]byte(nil), data...), "\"" + digest + "\"", kind}
	return p, nil
}
func (a *Assets) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" && r.Method != "HEAD" {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", 405)
		return
	}
	a.mu.RLock()
	v, ok := a.entries[r.URL.Path]
	a.mu.RUnlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", v.kind)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("ETag", v.tag)
	http.ServeContent(w, r, path.Base(r.URL.Path), time.Time{}, bytes.NewReader(v.data))
}
