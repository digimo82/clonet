package config

import "testing"

func cleanAuthEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{"CLONET_DATABASE_URL", "CLONET_OIDC_ISSUER", "CLONET_OIDC_AUDIENCE", "CLONET_ALLOWED_ORIGINS"} {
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

func TestAllowedOriginsAreValidatedAndDeduplicated(t *testing.T) {
	cleanAuthEnv(t)
	t.Setenv("CLONET_ENV", "development")
	t.Setenv("CLONET_ALLOWED_ORIGINS", "https://console.example, http://localhost:5173,https://console.example")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.AllowedOrigins) != 2 {
		t.Fatalf("origins = %#v, want 2", cfg.AllowedOrigins)
	}
}

func TestAllowedOriginsRejectUnsafeAndNonOriginURLs(t *testing.T) {
	for _, value := range []string{"http://console.example", "https://user:pass@example.com", "https://example.com/path", "*"} {
		t.Run(value, func(t *testing.T) {
			if _, err := parseAllowedOrigins(value, "production"); err == nil {
				t.Fatalf("expected %q to be rejected", value)
			}
		})
	}
}
