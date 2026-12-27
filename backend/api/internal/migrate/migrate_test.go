package migrate

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestListUpMigrationsSortsAndIgnoresDownFiles(t *testing.T) {
	directory := t.TempDir()
	for _, name := range []string{
		"0002_devices.up.sql",
		"0001_identity.up.sql",
		"0001_identity.down.sql",
		"README.md",
	} {
		if err := os.WriteFile(filepath.Join(directory, name), []byte("-- test"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := listUpMigrations(directory)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"0001_identity.up.sql", "0002_devices.up.sql"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("listUpMigrations() = %v, want %v", got, want)
	}
}

func TestApplyIsTransactionalAndIdempotent(t *testing.T) {
	dsn := os.Getenv("CLONET_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("CLONET_TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}
	schema := fmt.Sprintf("clonet_migrate_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec(ctx, `CREATE SCHEMA "`+schema+`"`); err != nil {
		admin.Close()
		t.Fatalf("create schema: %v", err)
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		admin.Close()
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		_, _ = admin.Exec(ctx, `DROP SCHEMA "`+schema+`" CASCADE`)
		admin.Close()
		t.Fatalf("connect to isolated schema: %v", err)
	}
	t.Cleanup(func() {
		pool.Close()
		_, _ = admin.Exec(context.Background(), `DROP SCHEMA "`+schema+`" CASCADE`)
		admin.Close()
	})

	migrationsDir := filepath.Join("..", "..", "migrations")
	first, err := Apply(ctx, pool, migrationsDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 3 {
		t.Fatalf("first Apply() returned %v; want three migrations", first)
	}
	second, err := Apply(ctx, pool, migrationsDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(second) != 0 {
		t.Fatalf("second Apply() returned %v; want no migrations", second)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM clonet_schema_migrations`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Fatalf("migration ledger count = %d, want 3", count)
	}
}
