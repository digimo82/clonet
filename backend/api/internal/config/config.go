package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	ListenAddr   string
	Environment  string
	DatabaseURL  string
	OIDCIssuer   string
	OIDCAudience string
}

func Load() (Config, error) {
	cfg := Config{
		ListenAddr:   valueOrDefault("CLONET_LISTEN_ADDR", ":8080"),
		Environment:  valueOrDefault("CLONET_ENV", "development"),
		DatabaseURL:  valueOrDefault("CLONET_DATABASE_URL", ""),
		OIDCIssuer:   valueOrDefault("CLONET_OIDC_ISSUER", ""),
		OIDCAudience: valueOrDefault("CLONET_OIDC_AUDIENCE", ""),
	}
	if cfg.ListenAddr == "" {
		return Config{}, fmt.Errorf("CLONET_LISTEN_ADDR must not be empty")
	}
	switch cfg.Environment {
	case "development", "test", "production":
	default:
		return Config{}, fmt.Errorf("CLONET_ENV must be development, test, or production")
	}

	configured := 0
	for _, value := range []string{cfg.DatabaseURL, cfg.OIDCIssuer, cfg.OIDCAudience} {
		if value != "" {
			configured++
		}
	}
	if configured != 0 && configured != 3 {
		return Config{}, fmt.Errorf("CLONET_DATABASE_URL, CLONET_OIDC_ISSUER and CLONET_OIDC_AUDIENCE must be configured together")
	}
	if cfg.Environment == "production" && configured != 3 {
		return Config{}, fmt.Errorf("database and OIDC configuration are required in production")
	}
	return cfg, nil
}

func valueOrDefault(key, fallback string) string {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	return strings.TrimSpace(value)
}
