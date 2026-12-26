package config

import "testing"

func TestLoadRejectsEmptyListenAddress(t *testing.T) {
	t.Setenv("CLONET_LISTEN_ADDR", "")
	t.Setenv("CLONET_ENV", "development")

	if _, err := Load(); err == nil {
		t.Fatal("Load() expected an error for an empty listen address")
	}
}

func TestLoadRejectsUnknownEnvironment(t *testing.T) {
	t.Setenv("CLONET_LISTEN_ADDR", ":9090")
	t.Setenv("CLONET_ENV", "staging")

	if _, err := Load(); err == nil {
		t.Fatal("Load() expected an error for unknown environment")
	}
}
