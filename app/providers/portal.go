package providers

import (
	"context"
	"os"

	portalcfg "github.com/krewire/krewire.github.io/app/config"
	"github.com/krewire/krewire.github.io/routes"
	"pkg.krewire.com/go/app"
	"pkg.krewire.com/go/web/router"
)

// NewApp constructs the krewire.github.io community portal on
// pkg.krewire.com/go/app using TargetService, AppProvider, Container bindings,
// and DefaultHTTPRunner so the read-only portal serves without requiring
// session APP_KEY secrets.
func NewApp(cfg portalcfg.PortalConfig, siteRoot string) (*app.Application, error) {
	if siteRoot == "" {
		wd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		siteRoot = wd
	}

	a := app.New(app.Config{
		Name:              "krewire.github.io",
		Target:            string(app.TargetService),
		Environment:       cfg.Environment,
		Addr:              cfg.Addr,
		HealthPath:        "/healthz",
		DisableCSRF:       true,
		DisableErrorFiles: true,
	})

	a.Use(app.AppProvider{
		ProviderName: "site-portal",
		OnRegister: func(a *app.Application) error {
			a.Bind("portal_name", "krewire.github.io")
			a.Bind("portal_config", cfg)
			a.Bind("site_root", siteRoot)
			return nil
		},
		Hooks: []app.Hook{
			{
				OnStart: func(_ context.Context) error {
					a.Logger().Info("starting krewire.github.io portal", "addr", cfg.Addr, "env", cfg.Environment, "site_root", siteRoot)
					return nil
				},
				OnStop: func(_ context.Context) error {
					a.Logger().Info("stopping krewire.github.io portal")
					return nil
				},
			},
		},
		Routes: []func(r *router.Router){routes.RegisterAPI},
	})

	if _, err := a.MountSite(siteRoot); err != nil {
		return nil, err
	}

	a.UseRunner(a.DefaultHTTPRunner())
	return a, nil
}
