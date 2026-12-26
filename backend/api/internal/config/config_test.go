package config

import "testing"

func cleanAuthEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{"CLONET_DATABASE_URL", "CLONET_OIDC_ISSUER", "CLONET_OIDC_AUDIENCE"} {
		t.Setenv(key, "")
	}
}

func TestLoadRejectsEmptyListenAddress(t *testing.T) {
	cleanAuthEnv(t)
	t.Setenv("CLONET_LISTEN_ADDR", "")
	t.Setenv("CLONET_ENV", "development")
	if _, err := Load(); err == nil {
		t.Fatal("expected empty listen address error")
	}
}

func TestLoadRejectsUnknownEnvironment(t *testing.T) {
	cleanAuthEnv(t)
	t.Setenv("CLONET_LISTEN_ADDR", ":9090")
	t.Setenv("CLONET_ENV", "staging")
	if _, err := Load(); err == nil {
		t.Fatal("expected unknown environment error")
	}
}

func TestProductionRequiresDatabaseAndOIDC(t *testing.T) {
	cleanAuthEnv(t)
	t.Setenv("CLONET_ENV", "production")
	if _, err := Load(); err == nil {
		t.Fatal("expected production auth configuration error")
	}
}

func TestAuthConfigurationMustBeComplete(t *testing.T) {
	cleanAuthEnv(t)
	t.Setenv("CLONET_DATABASE_URL", "postgres://localhost/clonet")
	t.Setenv("CLONET_ENV", "development")
	if _, err := Load(); err == nil {
		t.Fatal("expected partial auth configuration error")
	}
}

func TestDevelopmentCanRunWithoutExternalServices(t *testing.T) {
	cleanAuthEnv(t)
	t.Setenv("CLONET_ENV", "development")
	if _, err := Load(); err != nil {
		t.Fatalf("Load() error = %v", err)
	}
}
