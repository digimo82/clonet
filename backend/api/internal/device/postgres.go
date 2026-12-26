package device

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepository persists gateway enrollment and credentials. Callers must
// apply the versioned SQL migrations explicitly before using this repository.
type PostgresRepository struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool, now: time.Now}
}

func (r *PostgresRepository) IssueEnrollment(ctx context.Context, accountID string, ttl time.Duration) (string, time.Time, error) {
	accountID = strings.TrimSpace(accountID)
	if accountID == "" || ttl <= 0 || ttl > MaxEnrollmentTTL {
		return "", time.Time{}, ErrInvalidInput
	}
	token, err := randomSecret(32)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("generate enrollment token: %w", err)
	}
	expiresAt := r.now().UTC().Add(ttl)
	_, err = r.pool.Exec(ctx,
		`INSERT INTO device_enrollments (token_hash, account_id, expires_at) VALUES ($1, $2, $3)`,
		digestBytes(token), accountID, expiresAt)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("store enrollment: %w", err)
	}
	return token, expiresAt, nil
}

func (r *PostgresRepository) Enroll(ctx context.Context, token, name string) (Device, string, error) {
	name = strings.TrimSpace(name)
	if token == "" || name == "" || len(name) > 100 {
		return Device{}, "", ErrInvalidInput
	}
	deviceID, err := randomID()
	if err != nil {
		return Device{}, "", fmt.Errorf("generate device ID: %w", err)
	}
	credential, err := randomSecret(32)
	if err != nil {
		return Device{}, "", fmt.Errorf("generate device credential: %w", err)
	}

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return Device{}, "", fmt.Errorf("begin enrollment transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var accountID string
	err = tx.QueryRow(ctx,
		`DELETE FROM device_enrollments
		 WHERE token_hash = $1 AND expires_at > now()
		 RETURNING account_id::text`,
		digestBytes(token)).Scan(&accountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Device{}, "", ErrInvalidEnrollment
	}
	if err != nil {
		return Device{}, "", fmt.Errorf("consume enrollment: %w", err)
	}

	now := r.now().UTC()
	_, err = tx.Exec(ctx,
		`INSERT INTO devices (id, account_id, name, credential_hash, created_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		deviceID, accountID, name, digestBytes(credential), now)
	if err != nil {
		return Device{}, "", fmt.Errorf("create device: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Device{}, "", fmt.Errorf("commit enrollment: %w", err)
	}
	return Device{ID: deviceID, AccountID: accountID, Name: name, CreatedAt: now}, credential, nil
}

func (r *PostgresRepository) Authenticate(ctx context.Context, credential string) (Device, error) {
	if credential == "" {
		return Device{}, ErrInvalidCredential
	}
	device, err := scanDevice(r.pool.QueryRow(ctx,
		`UPDATE devices SET last_seen_at = now()
		 WHERE credential_hash = $1 AND revoked_at IS NULL
		 RETURNING id::text, account_id::text, name, created_at, last_seen_at, revoked_at`,
		digestBytes(credential)))
	if err == nil {
		return device, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Device{}, fmt.Errorf("authenticate device: %w", err)
	}
	var revoked bool
	err = r.pool.QueryRow(ctx,
		`SELECT revoked_at IS NOT NULL FROM devices WHERE credential_hash = $1`,
		digestBytes(credential)).Scan(&revoked)
	if errors.Is(err, pgx.ErrNoRows) {
		return Device{}, ErrInvalidCredential
	}
	if err != nil {
		return Device{}, fmt.Errorf("check device credential: %w", err)
	}
	if revoked {
		return Device{}, ErrDeviceRevoked
	}
	return Device{}, ErrInvalidCredential
}

func (r *PostgresRepository) RotateCredential(ctx context.Context, current string) (string, error) {
	if current == "" {
		return "", ErrInvalidCredential
	}
	replacement, err := randomSecret(32)
	if err != nil {
		return "", fmt.Errorf("generate replacement credential: %w", err)
	}
	tag, err := r.pool.Exec(ctx,
		`UPDATE devices SET credential_hash = $1
		 WHERE credential_hash = $2 AND revoked_at IS NULL`,
		digestBytes(replacement), digestBytes(current))
	if err != nil {
		return "", fmt.Errorf("rotate device credential: %w", err)
	}
	if tag.RowsAffected() == 1 {
		return replacement, nil
	}
	var revoked bool
	err = r.pool.QueryRow(ctx,
		`SELECT revoked_at IS NOT NULL FROM devices WHERE credential_hash = $1`,
		digestBytes(current)).Scan(&revoked)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrInvalidCredential
	}
	if err != nil {
		return "", fmt.Errorf("check current device credential: %w", err)
	}
	if revoked {
		return "", ErrDeviceRevoked
	}
	return "", ErrInvalidCredential
}

func (r *PostgresRepository) Revoke(ctx context.Context, accountID, deviceID string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE devices SET revoked_at = COALESCE(revoked_at, now())
		 WHERE account_id = $1 AND id = $2`, strings.TrimSpace(accountID), deviceID)
	if err != nil {
		return fmt.Errorf("revoke device: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) Get(ctx context.Context, accountID, deviceID string) (Device, error) {
	device, err := scanDevice(r.pool.QueryRow(ctx,
		`SELECT id::text, account_id::text, name, created_at, last_seen_at, revoked_at
		 FROM devices WHERE account_id = $1 AND id = $2`,
		strings.TrimSpace(accountID), deviceID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Device{}, ErrNotFound
	}
	if err != nil {
		return Device{}, fmt.Errorf("get device: %w", err)
	}
	return device, nil
}

func scanDevice(row pgx.Row) (Device, error) {
	var device Device
	var lastSeen, revoked *time.Time
	err := row.Scan(&device.ID, &device.AccountID, &device.Name, &device.CreatedAt, &lastSeen, &revoked)
	if err != nil {
		return Device{}, err
	}
	if lastSeen != nil {
		device.LastSeenAt = *lastSeen
	}
	if revoked != nil {
		device.RevokedAt = *revoked
	}
	return device, nil
}

func digestBytes(value string) []byte {
	sum := digest(value)
	return sum[:]
}

func (r *PostgresRepository) List(ctx context.Context, accountID string) ([]Device, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id::text, account_id::text, name, created_at, last_seen_at, revoked_at
		 FROM devices WHERE account_id = $1 ORDER BY created_at DESC, id`,
		strings.TrimSpace(accountID))
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	defer rows.Close()

	devices := make([]Device, 0)
	for rows.Next() {
		var item Device
		var lastSeen, revoked *time.Time
		if err := rows.Scan(&item.ID, &item.AccountID, &item.Name, &item.CreatedAt, &lastSeen, &revoked); err != nil {
			return nil, fmt.Errorf("scan device: %w", err)
		}
		if lastSeen != nil {
			item.LastSeenAt = *lastSeen
		}
		if revoked != nil {
			item.RevokedAt = *revoked
		}
		devices = append(devices, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate devices: %w", err)
	}
	return devices, nil
}
