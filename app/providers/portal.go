package providers

import (
	"context"
	"os"

	portalcfg "github.com/krewire/krewire.github.io/app/config"
	"github.com/krewire/krewire.github.io/routes"
	kapp "pkg.krewire.com/go/app"
	"pkg.krewire.com/go/web/router"
)

// NewApp constructs the krewire.github.io community portal on
// pkg.krewire.com/go/app using TargetService, AppProvider, Container bindings,
// and DefaultHTTPRunner so the read-only portal serves without requiring
// session APP_KEY secrets.
func NewApp(cfg portalcfg.PortalConfig, siteRoot string) (*kapp.Application, error) {
	if siteRoot == "" {
		wd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		siteRoot = wd
	}

	application := kapp.New(kapp.Config{
		Name:              "krewire.github.io",
		Target:            string(kapp.TargetService),
		Environment:       cfg.Environment,
		Addr:              cfg.Addr,
		HealthPath:        "/healthz",
		DisableCSRF:       true,
		DisableErrorFiles: true,
	})

	application.Use(kapp.AppProvider{
		ProviderName: "site-portal",
		OnRegister: func(ap *kapp.Application) error {
			ap.Bind("portal_name", "krewire.github.io")
			ap.Bind("portal_config", cfg)
			ap.Bind("site_root", siteRoot)
			return nil
		},
		Hooks: []kapp.Hook{
			{
				OnStart: func(_ context.Context) error {
					application.Logger().Info("starting krewire.github.io portal", "addr", cfg.Addr, "env", cfg.Environment, "site_root", siteRoot)
					return nil
				},
				OnStop: func(_ context.Context) error {
					application.Logger().Info("stopping krewire.github.io portal")
					return nil
				},
			},
		},
		Routes: []func(r *router.Router){routes.RegisterAPI},
	})

	if _, err := application.MountSite(siteRoot); err != nil {
		return nil, err
	}

	application.UseRunner(application.DefaultHTTPRunner())
	return application, nil
}
