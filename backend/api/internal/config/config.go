package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

type Config struct {
	ListenAddr     string
	Environment    string
	DatabaseURL    string
	OIDCIssuer     string
	OIDCAudience   string
	AllowedOrigins []string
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
	origins, err := parseAllowedOrigins(valueOrDefault("CLONET_ALLOWED_ORIGINS", ""), cfg.Environment)
	if err != nil {
		return Config{}, err
	}
	cfg.AllowedOrigins = origins
	return cfg, nil
}

func parseAllowedOrigins(raw, environment string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	seen := make(map[string]struct{})
	origins := make([]string, 0)
	for _, item := range strings.Split(raw, ",") {
		origin := strings.TrimSpace(item)
		parsed, err := url.Parse(origin)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" || parsed.User != nil ||
			parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" ||
			strings.ContainsAny(origin, "?#") {
			return nil, fmt.Errorf("CLONET_ALLOWED_ORIGINS contains an invalid origin")
		}
		if parsed.Scheme != "https" && !(environment != "production" && parsed.Scheme == "http" &&
			(parsed.Hostname() == "localhost" || parsed.Hostname() == "127.0.0.1")) {
			return nil, fmt.Errorf("CLONET_ALLOWED_ORIGINS must use HTTPS (except localhost in development)")
		}
		if _, ok := seen[origin]; !ok {
			seen[origin] = struct{}{}
			origins = append(origins, origin)
		}
	}
	return origins, nil
}

func valueOrDefault(key, fallback string) string {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	return strings.TrimSpace(value)
}
