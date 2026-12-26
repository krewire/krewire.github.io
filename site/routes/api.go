package routes

import (
	"net/http"

	"pkg.krewire.com/go/web"
	"pkg.krewire.com/go/web/router"
)

// RegisterAPI mounts JSON API endpoints for krewire.github.io.
func RegisterAPI(r *router.Router) {
	r.WithMiddleware("api").GET("/api/framework").Name("api.framework").Handle(func(w http.ResponseWriter, _ *http.Request, _ router.Params) {
		web.Respond().JSON(map[string]any{
			"site":      "krewire.github.io",
			"runtime":   "pkg.krewire.com/go/app",
			"pillars":   []string{"Libraries", "TUI", "UI", "Test"},
			"languages": []string{"go", "ts", "rs", "php", "py"},
			"lockIn":    false,
		}).Write(w)
	})
}
