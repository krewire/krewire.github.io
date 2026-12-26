package config

import (
	"os"
	"strings"

	goconfig "pkg.krewire.com/go/config"
)

// PortalConfig holds server and environment settings for krewire.github.io.
type PortalConfig struct {
	Addr        string `yaml:"addr" env:"KREWIRE_ADDR"`
	Environment string `yaml:"env" env:"KREWIRE_ENV"`
}

// Defaults returns baseline settings for krewire.github.io.
func Defaults() PortalConfig {
	return PortalConfig{
		Addr:        ":8080",
		Environment: "production",
	}
}

// Load merges Defaults, an optional YAML config file, and environment overrides.
func Load(path string) (PortalConfig, error) {
	cfg := Defaults()
	if strings.TrimSpace(path) != "" {
		if err := goconfig.LoadOrDefault(path, &cfg); err != nil {
			return PortalConfig{}, err
		}
	}
	if err := goconfig.OverrideEnv(&cfg, goconfig.WithPrefix("KREWIRE")); err != nil {
		return PortalConfig{}, err
	}
	return cfg, nil
}

// FromEnv loads defaults with optional KREWIRE_CONFIG_FILE and env overrides.
func FromEnv() (PortalConfig, error) {
	return Load(os.Getenv("KREWIRE_CONFIG_FILE"))
}
