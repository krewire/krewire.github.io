package app

import (
	"encoding/json"
	"net/http"
	"os"

	"pkg.krewire.com/go/app"
	"pkg.krewire.com/go/web/router"
)

// New constructs the krewire.github.io community portal powered 100% by pkg.krewire.com/go/app.
func New(siteRoot string) (*krewire.Application, error) {
	if siteRoot == "" {
		wd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		siteRoot = wd
	}

	env := os.Getenv("KREWIRE_ENV")
	if env == "" {
		env = "production"
	}
	addr := os.Getenv("KREWIRE_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	application := krewire.New(krewire.Config{
		Name:        "krewire.github.io",
		Environment: env,
		Addr:        addr,
		HealthPath:  "/healthz",
	})

	application.Route(func(r *router.Router) {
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
	})

	if _, err := application.MountSite(siteRoot); err != nil {
		return nil, err
	}

	return application, nil
}
