package providers_test

import (
	"context"
	"net/http"
	"path/filepath"
	"testing"

	portalcfg "github.com/krewire/krewire.github.io/app/config"
	"github.com/krewire/krewire.github.io/app/providers"
	"pkg.krewire.com/go/app"
	"pkg.krewire.com/go/app/testkit"
	test "pkg.krewire.com/go/testing"
)

func TestKrewireGitHubIoApp(t *testing.T) {
	t.Setenv("APP_KEY", "")

	testkit.Describe(t, "krewire.github.io on pkg.krewire.com/go/app", func(s *test.Suite) {
		s.It("serves the open-source portal, healthz, and framework metadata", func(t *testing.T) {
			siteRoot := filepath.Clean(filepath.Join("..", ".."))
			application, err := providers.NewApp(portalcfg.Defaults(), siteRoot)
			if err != nil {
				t.Fatalf("providers.NewApp(%q): %v", siteRoot, err)
			}
			if application.Target() != app.TargetService {
				t.Fatalf("Target() = %q, want service", application.Target())
			}
			if err := application.Boot(context.Background()); err != nil {
				t.Fatalf("Boot: %v", err)
			}
			t.Cleanup(func() {
				_ = application.Shutdown(context.Background())
			})

			if name, ok := application.Resolve("portal_name"); !ok || name != "krewire.github.io" {
				t.Fatalf("portal_name = (%v, %v), want (krewire.github.io, true)", name, ok)
			}
			if _, ok := application.Resolve("portal_config"); !ok {
				t.Fatal("expected portal_config bound in container")
			}
			if root, ok := application.Resolve("site_root"); !ok || root != siteRoot {
				t.Fatalf("site_root = (%v, %v), want (%q, true)", root, ok, siteRoot)
			}

			client := testkit.New(t, application)

			health := client.Get("/healthz")
			client.AssertStatus(health, http.StatusOK)
			client.AssertContains(health, `"app":"krewire.github.io"`)

			meta := client.Get("/api/framework")
			client.AssertStatus(meta, http.StatusOK)
			client.AssertContains(meta, `"lockIn":false`)
			client.AssertContains(meta, `"target":"service"`)

			home := client.Get("/")
			client.AssertStatus(home, http.StatusOK)
			client.AssertContains(home, "Krewire")
			client.AssertContains(home, `data-component="Card"`)
			client.AssertContains(home, `data-component="Button"`)
			client.AssertContains(home, `data-component="Badge"`)
		})
	})
}
