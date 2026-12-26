package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	ListenAddr  string
	Environment string
}

func Load() (Config, error) {
	cfg := Config{
		ListenAddr:  valueOrDefault("CLONET_LISTEN_ADDR", ":8080"),
		Environment: valueOrDefault("CLONET_ENV", "development"),
	}
	if strings.TrimSpace(cfg.ListenAddr) == "" {
		return Config{}, fmt.Errorf("CLONET_LISTEN_ADDR must not be empty")
	}
	switch cfg.Environment {
	case "development", "test", "production":
	default:
		return Config{}, fmt.Errorf("CLONET_ENV must be development, test, or production")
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
