package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("CLONET_LISTEN_ADDR", "")
	t.Setenv("CLONET_ENV", "development")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.ListenAddr != "" {
		t.Fatalf("ListenAddr = %q, want empty to be rejected by caller validation", cfg.ListenAddr)
	}
}

func TestLoadRejectsUnknownEnvironment(t *testing.T) {
	t.Setenv("CLONET_LISTEN_ADDR", ":9090")
	t.Setenv("CLONET_ENV", "staging")

	if _, err := Load(); err == nil {
		t.Fatal("Load() expected an error for unknown environment")
	}
}
