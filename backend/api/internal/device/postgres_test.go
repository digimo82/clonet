package device

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func integrationRepository(t *testing.T) (*PostgresRepository, *pgxpool.Pool, string) {
	t.Helper()
	dsn := os.Getenv("CLONET_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("CLONET_TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}
	schema := fmt.Sprintf("clonet_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec(ctx, `CREATE SCHEMA "`+schema+`"`); err != nil {
		admin.Close()
		t.Fatalf("create test schema: %v", err)
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		admin.Close()
		t.Fatalf("parse PostgreSQL config: %v", err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		_, _ = admin.Exec(ctx, `DROP SCHEMA "`+schema+`" CASCADE`)
		admin.Close()
		t.Fatalf("connect to isolated schema: %v", err)
	}
	migrationPath := filepath.Join("..", "..", "migrations", "0001_identity_devices.up.sql")
	migration, err := os.ReadFile(migrationPath)
	if err != nil {
		pool.Close()
		_, _ = admin.Exec(ctx, `DROP SCHEMA "`+schema+`" CASCADE`)
		admin.Close()
		t.Fatalf("read migration: %v", err)
	}
	if _, err := pool.Exec(ctx, string(migration)); err != nil {
		pool.Close()
		_, _ = admin.Exec(ctx, `DROP SCHEMA "`+schema+`" CASCADE`)
		admin.Close()
		t.Fatalf("apply migration: %v", err)
	}
	sharingMigrationPath := filepath.Join("..", "..", "migrations", "0002_device_sharing_grants.up.sql")
	sharingMigration, err := os.ReadFile(sharingMigrationPath)
	if err != nil {
		pool.Close()
		_, _ = admin.Exec(ctx, `DROP SCHEMA "`+schema+`" CASCADE`)
		admin.Close()
		t.Fatalf("read sharing migration: %v", err)
	}
	if _, err := pool.Exec(ctx, string(sharingMigration)); err != nil {
		pool.Close()
		_, _ = admin.Exec(ctx, `DROP SCHEMA "`+schema+`" CASCADE`)
		admin.Close()
		t.Fatalf("apply sharing migration: %v", err)
	}

	lineMigrationPath := filepath.Join("..", "..", "migrations", "0003_device_lines.up.sql")
	lineMigration, err := os.ReadFile(lineMigrationPath)
	if err != nil {
		pool.Close()
		_, _ = admin.Exec(ctx, `DROP SCHEMA "`+schema+`" CASCADE`)
		admin.Close()
		t.Fatalf("read line migration: %v", err)
	}
	if _, err := pool.Exec(ctx, string(lineMigration)); err != nil {
		pool.Close()
		_, _ = admin.Exec(ctx, `DROP SCHEMA "`+schema+`" CASCADE`)
		admin.Close()
		t.Fatalf("apply line migration: %v", err)
	}

	presenceMigrationPath := filepath.Join("..", "..", "migrations", "0004_gateway_presence.up.sql")
	presenceMigration, err := os.ReadFile(presenceMigrationPath)
	if err != nil {
		pool.Close()
		_, _ = admin.Exec(ctx, `DROP SCHEMA "`+schema+`" CASCADE`)
		admin.Close()
		t.Fatalf("read presence migration: %v", err)
	}
	if _, err := pool.Exec(ctx, string(presenceMigration)); err != nil {
		pool.Close()
		_, _ = admin.Exec(ctx, `DROP SCHEMA "`+schema+`" CASCADE`)
		admin.Close()
		t.Fatalf("apply presence migration: %v", err)
	}
	t.Cleanup(func() {
		pool.Close()
		dropCtx, dropCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer dropCancel()
		_, _ = admin.Exec(dropCtx, `DROP SCHEMA "`+schema+`" CASCADE`)
		admin.Close()
	})
	return NewPostgresRepository(pool), pool, schema
}

func TestPostgresPresenceSessionFencingAndCapabilityReport(t *testing.T) {
	repo, pool, _ := integrationRepository(t)
	ctx := context.Background()
	owner := createTestAccount(t, pool)
	token, _, err := repo.IssueEnrollment(ctx, owner, DefaultEnrollmentTTL)
	if err != nil {
		t.Fatal(err)
	}
	gateway, _, err := repo.Enroll(ctx, token, "Presence test gateway")
	if err != nil {
		t.Fatal(err)
	}
	firstSession, err := randomID()
	if err != nil {
		t.Fatal(err)
	}
	secondSession, err := randomID()
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.MarkOnline(ctx, gateway.ID, firstSession); err != nil {
		t.Fatal(err)
	}
	report := CapabilityReport{SMS: true, Voice: false, Data: true}
	if err := repo.UpdateCapabilities(ctx, gateway.ID, firstSession, report); err != nil {
		t.Fatal(err)
	}
	if err := repo.MarkOnline(ctx, gateway.ID, secondSession); err != nil {
		t.Fatal(err)
	}
	if err := repo.TouchPresence(ctx, gateway.ID, firstSession); !errors.Is(err, ErrPresenceSessionLost) {
		t.Fatalf("stale session heartbeat error = %v, want ErrPresenceSessionLost", err)
	}
	if err := repo.MarkOffline(ctx, gateway.ID, firstSession); err != nil {
		t.Fatal(err)
	}
	current, err := repo.Get(ctx, owner, gateway.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.PresenceState != PresenceOnline || current.ReportedCapabilities != (CapabilityReport{}) {
		t.Fatalf("stale disconnect changed current session: %+v", current)
	}
	if err := repo.UpdateCapabilities(ctx, gateway.ID, secondSession, report); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "UPDATE devices SET presence_expires_at = now() - interval '1 second' WHERE id::text = $1", gateway.ID); err != nil {
		t.Fatal(err)
	}
	expired, err := repo.Get(ctx, owner, gateway.ID)
	if err != nil {
		t.Fatal(err)
	}
	if expired.PresenceState != PresenceOffline {
		t.Fatalf("expired presence state = %s, want offline", expired.PresenceState)
	}
	if err := repo.TouchPresence(ctx, gateway.ID, secondSession); !errors.Is(err, ErrPresenceSessionLost) {
		t.Fatalf("expired session heartbeat error = %v, want ErrPresenceSessionLost", err)
	}
	if err := repo.MarkOffline(ctx, gateway.ID, secondSession); err != nil {
		t.Fatal(err)
	}
	current, err = repo.Get(ctx, owner, gateway.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.PresenceState != PresenceOffline || current.ReportedCapabilities != report {
		t.Fatalf("offline presence/report = (%s, %+v), want offline and last report retained", current.PresenceState, current.ReportedCapabilities)
	}
}

func createTestAccount(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(), `INSERT INTO accounts DEFAULT VALUES RETURNING id::text`).Scan(&id); err != nil {
		t.Fatalf("create test account: %v", err)
	}
	return id
}

func TestPostgresEnrollmentLifecycleAndAccountIsolation(t *testing.T) {
	repo, pool, _ := integrationRepository(t)
	ctx := context.Background()
	owner := createTestAccount(t, pool)
	other := createTestAccount(t, pool)

	token, _, err := repo.IssueEnrollment(ctx, owner, DefaultEnrollmentTTL)
	if err != nil {
		t.Fatal(err)
	}
	device, credential, err := repo.Enroll(ctx, token, "Production gateway")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := repo.Enroll(ctx, token, "Replay"); !errors.Is(err, ErrInvalidEnrollment) {
		t.Fatalf("replay error = %v, want ErrInvalidEnrollment", err)
	}
	if got, err := repo.Authenticate(ctx, credential); err != nil || got.ID != device.ID {
		t.Fatalf("authenticate = (%+v, %v), want device %s", got, err, device.ID)
	}
	if _, err := repo.Get(ctx, other, device.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-account lookup error = %v, want ErrNotFound", err)
	}
	if err := repo.Revoke(ctx, other, device.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-account revoke error = %v, want ErrNotFound", err)
	}
	replacement, err := repo.RotateCredential(ctx, credential)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Authenticate(ctx, credential); !errors.Is(err, ErrInvalidCredential) {
		t.Fatalf("old credential error = %v, want ErrInvalidCredential", err)
	}
	if _, err := repo.Authenticate(ctx, replacement); err != nil {
		t.Fatalf("replacement credential failed: %v", err)
	}
	if err := repo.Revoke(ctx, owner, device.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Authenticate(ctx, replacement); !errors.Is(err, ErrDeviceRevoked) {
		t.Fatalf("revoked credential error = %v, want ErrDeviceRevoked", err)
	}
}

func TestPostgresEnrollmentExpires(t *testing.T) {
	repo, pool, _ := integrationRepository(t)
	ctx := context.Background()
	owner := createTestAccount(t, pool)
	token, _, err := repo.IssueEnrollment(ctx, owner, DefaultEnrollmentTTL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx,
		`UPDATE device_enrollments SET expires_at = now() - interval '1 second' WHERE token_hash = $1`,
		digestBytes(token)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := repo.Enroll(ctx, token, "Expired gateway"); !errors.Is(err, ErrInvalidEnrollment) {
		t.Fatalf("expired enrollment error = %v, want ErrInvalidEnrollment", err)
	}
}

func TestPostgresConcurrentEnrollmentHasSingleWinner(t *testing.T) {
	repo, pool, _ := integrationRepository(t)
	ctx := context.Background()
	owner := createTestAccount(t, pool)
	token, _, err := repo.IssueEnrollment(ctx, owner, DefaultEnrollmentTTL)
	if err != nil {
		t.Fatal(err)
	}

	const attempts = 10
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0
	unexpected := make([]error, 0)
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, enrollErr := repo.Enroll(ctx, token, "Concurrent gateway")
			mu.Lock()
			defer mu.Unlock()
			if enrollErr == nil {
				successes++
			} else if !errors.Is(enrollErr, ErrInvalidEnrollment) {
				unexpected = append(unexpected, enrollErr)
			}
		}()
	}
	wg.Wait()
	if len(unexpected) > 0 {
		t.Fatalf("unexpected enrollment errors: %v", unexpected)
	}
	if successes != 1 {
		t.Fatalf("successful enrollments = %d, want exactly one", successes)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM devices`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("persisted device count = %d, want 1", count)
	}
}

var _ = pgx.ErrNoRows

func TestPostgresCapabilityGrantLifecycleAndIsolation(t *testing.T) {
	repo, pool, _ := integrationRepository(t)
	ctx := context.Background()
	owner := createTestAccount(t, pool)
	grantee := createTestAccount(t, pool)
	outsider := createTestAccount(t, pool)

	token, _, err := repo.IssueEnrollment(ctx, owner, DefaultEnrollmentTTL)
	if err != nil {
		t.Fatal(err)
	}
	gateway, _, err := repo.Enroll(ctx, token, "Shared gateway")
	if err != nil {
		t.Fatal(err)
	}

	grant, err := repo.CreateGrant(ctx, owner, gateway.ID, grantee, CapabilitySMS)
	if err != nil {
		t.Fatal(err)
	}
	if grant.Capability != CapabilitySMS || grant.GranteeAccountID != grantee || grant.OwnerAccountID != owner {
		t.Fatalf("unexpected grant: %+v", grant)
	}
	for _, capability := range []Capability{CapabilitySMS, CapabilityVoice, CapabilityData} {
		allowed, err := repo.HasCapability(ctx, grantee, gateway.ID, capability)
		if err != nil {
			t.Fatal(err)
		}
		if allowed != (capability == CapabilitySMS) {
			t.Errorf("HasCapability(%s) = %v, want %v", capability, allowed, capability == CapabilitySMS)
		}
	}
	if _, err := pool.Exec(ctx, `UPDATE accounts SET status = 'suspended' WHERE id = $1`, grantee); err != nil {
		t.Fatal(err)
	}
	if allowed, err := repo.HasCapability(ctx, grantee, gateway.ID, CapabilitySMS); err != nil || allowed {
		t.Fatalf("suspended grantee access = (%v, %v), want (false, nil)", allowed, err)
	}
	if _, err := repo.CreateGrant(ctx, owner, gateway.ID, grantee, CapabilityVoice); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("grant to suspended account error = %v, want ErrInvalidInput", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE accounts SET status = 'active' WHERE id = $1`, grantee); err != nil {
		t.Fatal(err)
	}
	if allowed, err := repo.HasCapability(ctx, outsider, gateway.ID, CapabilitySMS); err != nil || allowed {
		t.Fatalf("outsider access = (%v, %v), want (false, nil)", allowed, err)
	}
	if _, err := repo.CreateGrant(ctx, outsider, gateway.ID, grantee, CapabilityVoice); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-owner grant error = %v, want ErrNotFound", err)
	}
	if _, err := repo.CreateGrant(ctx, owner, gateway.ID, grantee, CapabilitySMS); !errors.Is(err, ErrGrantExists) {
		t.Fatalf("duplicate grant error = %v, want ErrGrantExists", err)
	}
	if _, err := repo.CreateGrant(ctx, owner, gateway.ID, grantee, Capability("admin")); !errors.Is(err, ErrInvalidCapability) {
		t.Fatalf("invalid capability error = %v, want ErrInvalidCapability", err)
	}

	grants, err := repo.ListGrants(ctx, owner, gateway.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(grants) != 1 || grants[0].ID != grant.ID {
		t.Fatalf("listed grants = %+v, want exactly grant %s", grants, grant.ID)
	}
	if _, err := repo.ListGrants(ctx, outsider, gateway.ID); err != nil {
		t.Fatal(err)
	} else if otherGrants, _ := repo.ListGrants(ctx, outsider, gateway.ID); len(otherGrants) != 0 {
		t.Fatalf("cross-owner grant listing leaked rows: %+v", otherGrants)
	}

	if err := repo.RevokeGrant(ctx, outsider, grant.ID); !errors.Is(err, ErrGrantNotFound) {
		t.Fatalf("cross-owner revoke error = %v, want ErrGrantNotFound", err)
	}
	if err := repo.RevokeGrant(ctx, owner, grant.ID); err != nil {
		t.Fatal(err)
	}
	if allowed, err := repo.HasCapability(ctx, grantee, gateway.ID, CapabilitySMS); err != nil || allowed {
		t.Fatalf("revoked capability access = (%v, %v), want (false, nil)", allowed, err)
	}
	grants, err = repo.ListGrants(ctx, owner, gateway.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(grants) != 1 || grants[0].RevokedAt == nil {
		t.Fatalf("revoked grant not retained for audit: %+v", grants)
	}
}
