package routes

import (
	"encoding/json"
	"net/http"

	"pkg.krewire.com/go/web/router"
)

// RegisterAPI mounts JSON API endpoints for krewire.github.io.
func RegisterAPI(r *router.Router) {
	r.Get("/api/framework", func(w http.ResponseWriter, _ *http.Request, _ router.Params) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"site":      "krewire.github.io",
			"runtime":   "pkg.krewire.com/go/app",
			"pillars":   []string{"Libraries", "TUI", "UI", "Test"},
			"languages": []string{"go", "ts", "rs", "php", "py"},
			"lockIn":    false,
		})
	})
}
