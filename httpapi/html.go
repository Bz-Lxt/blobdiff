package httpapi

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed assets/*.html assets/*.css
var assets embed.FS

// staticFS returns the embedded web assets as an fs.FS rooted at assets/.
func staticFS() fs.FS {
	sub, err := fs.Sub(assets, "assets")
	if err != nil {
		return assets
	}
	return sub
}

// handleIndex serves the ops page. The root path renders the multi-view
// single-page app; any other path falls through to a 404 so the API routes
// stay authoritative.
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	data, err := assets.ReadFile("assets/index.html")
	if err != nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(fallbackHTML))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

// AssetReader returns a reader for an embedded asset by name, used by tests.
func AssetReader(name string) ([]byte, error) {
	if !strings.HasPrefix(name, "assets/") {
		name = "assets/" + name
	}
	return assets.ReadFile(name)
}
