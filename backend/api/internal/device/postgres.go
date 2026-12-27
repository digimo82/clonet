package device

import (
	"context"
	"encoding/json"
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
	return Device{ID: deviceID, AccountID: accountID, Name: name, CreatedAt: now, PresenceState: PresenceOffline}, credential, nil
}

func (r *PostgresRepository) Authenticate(ctx context.Context, credential string) (Device, error) {
	if credential == "" {
		return Device{}, ErrInvalidCredential
	}
	device, err := scanDevice(r.pool.QueryRow(ctx,
		`UPDATE devices SET last_seen_at = now()
		 WHERE credential_hash = $1 AND revoked_at IS NULL
		 RETURNING id::text, account_id::text, name, created_at, last_seen_at, revoked_at, CASE WHEN presence_state = 'online' AND presence_expires_at > now() THEN 'online' ELSE 'offline' END, reported_capabilities, presence_updated_at`,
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
		`UPDATE devices SET credential_hash = $1, presence_state = 'offline', presence_session_id = NULL, presence_expires_at = NULL, presence_updated_at = now()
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
		`UPDATE devices SET revoked_at = COALESCE(revoked_at, now()), presence_state = 'offline', presence_session_id = NULL, presence_expires_at = NULL, presence_updated_at = now()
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
		`SELECT id::text, account_id::text, name, created_at, last_seen_at, revoked_at, CASE WHEN presence_state = 'online' AND presence_expires_at > now() THEN 'online' ELSE 'offline' END, reported_capabilities, presence_updated_at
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
	var lastSeen, revoked, presenceUpdated *time.Time
	var presenceState string
	var reportJSON []byte
	err := row.Scan(&device.ID, &device.AccountID, &device.Name, &device.CreatedAt, &lastSeen, &revoked, &presenceState, &reportJSON, &presenceUpdated)
	if err != nil {
		return Device{}, err
	}
	if lastSeen != nil {
		device.LastSeenAt = *lastSeen
	}
	if revoked != nil {
		device.RevokedAt = *revoked
	}
	device.PresenceState = PresenceState(presenceState)
	if err := json.Unmarshal(reportJSON, &device.ReportedCapabilities); err != nil {
		return Device{}, fmt.Errorf("decode reported capabilities: %w", err)
	}
	device.PresenceUpdatedAt = presenceUpdated
	return device, nil
}

func digestBytes(value string) []byte {
	sum := digest(value)
	return sum[:]
}

func (r *PostgresRepository) List(ctx context.Context, accountID string) ([]Device, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id::text, account_id::text, name, created_at, last_seen_at, revoked_at, CASE WHEN presence_state = 'online' AND presence_expires_at > now() THEN 'online' ELSE 'offline' END, reported_capabilities, presence_updated_at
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
		var presenceState string
		var reportJSON []byte
		var presenceUpdated *time.Time
		if err := rows.Scan(&item.ID, &item.AccountID, &item.Name, &item.CreatedAt, &lastSeen, &revoked, &presenceState, &reportJSON, &presenceUpdated); err != nil {
			return nil, fmt.Errorf("scan device: %w", err)
		}
		if lastSeen != nil {
			item.LastSeenAt = *lastSeen
		}
		if revoked != nil {
			item.RevokedAt = *revoked
		}
		item.PresenceState = PresenceState(presenceState)
		if err := json.Unmarshal(reportJSON, &item.ReportedCapabilities); err != nil {
			return nil, fmt.Errorf("decode reported capabilities: %w", err)
		}
		item.PresenceUpdatedAt = presenceUpdated
		devices = append(devices, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate devices: %w", err)
	}
	return devices, nil
}

func (r *PostgresRepository) MarkOnline(ctx context.Context, deviceID, sessionID string) error {
	if strings.TrimSpace(deviceID) == "" || strings.TrimSpace(sessionID) == "" {
		return ErrInvalidInput
	}
	tag, err := r.pool.Exec(ctx,
		`UPDATE devices
		 SET presence_state = 'online', presence_session_id = $2::uuid,
		     presence_expires_at = now() + interval '90 seconds',
		     reported_capabilities = '{"sms":false,"voice":false,"data":false}'::jsonb,
		     presence_updated_at = now(), last_seen_at = now()
		 WHERE id::text = $1 AND revoked_at IS NULL`,
		strings.TrimSpace(deviceID), strings.TrimSpace(sessionID))
	if err != nil {
		return fmt.Errorf("mark gateway online: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrDeviceRevoked
	}
	return nil
}

func (r *PostgresRepository) UpdateCapabilities(ctx context.Context, deviceID, sessionID string, report CapabilityReport) error {
	encoded, err := json.Marshal(report)
	if err != nil {
		return fmt.Errorf("encode capability report: %w", err)
	}
	tag, err := r.pool.Exec(ctx,
		`UPDATE devices
		 SET reported_capabilities = $3::jsonb, last_seen_at = now(),
		     presence_expires_at = now() + interval '90 seconds', presence_updated_at = now()
		 WHERE id::text = $1 AND presence_session_id = $2::uuid
		   AND presence_state = 'online' AND presence_expires_at > now() AND revoked_at IS NULL`,
		strings.TrimSpace(deviceID), strings.TrimSpace(sessionID), encoded)
	if err != nil {
		return fmt.Errorf("update gateway capabilities: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrPresenceSessionLost
	}
	return nil
}

func (r *PostgresRepository) TouchPresence(ctx context.Context, deviceID, sessionID string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE devices
		 SET last_seen_at = now(), presence_expires_at = now() + interval '90 seconds'
		 WHERE id::text = $1 AND presence_session_id = $2::uuid
		   AND presence_state = 'online' AND presence_expires_at > now() AND revoked_at IS NULL`,
		strings.TrimSpace(deviceID), strings.TrimSpace(sessionID))
	if err != nil {
		return fmt.Errorf("touch gateway presence: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrPresenceSessionLost
	}
	return nil
}

func (r *PostgresRepository) MarkOffline(ctx context.Context, deviceID, sessionID string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE devices
		 SET presence_state = 'offline', presence_session_id = NULL,
		     presence_expires_at = NULL, presence_updated_at = now()
		 WHERE id::text = $1 AND presence_session_id = $2::uuid AND presence_state = 'online'`,
		strings.TrimSpace(deviceID), strings.TrimSpace(sessionID))
	if err != nil {
		return fmt.Errorf("mark gateway offline: %w", err)
	}
	return nil
}

func (r *PostgresRepository) CreateGrant(ctx context.Context, ownerAccountID, deviceID, granteeAccountID string, capability Capability) (SharingGrant, error) {
	ownerAccountID = strings.TrimSpace(ownerAccountID)
	granteeAccountID = strings.TrimSpace(granteeAccountID)
	deviceID = strings.TrimSpace(deviceID)
	if ownerAccountID == "" || granteeAccountID == "" || deviceID == "" || ownerAccountID == granteeAccountID {
		return SharingGrant{}, ErrInvalidInput
	}
	if !capability.Valid() {
		return SharingGrant{}, ErrInvalidCapability
	}
	var granteeExists bool
	if err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM accounts WHERE id::text = $1 AND status = 'active')`, granteeAccountID).Scan(&granteeExists); err != nil {
		return SharingGrant{}, fmt.Errorf("validate grantee account: %w", err)
	}
	if !granteeExists {
		return SharingGrant{}, ErrInvalidInput
	}
	grant, err := scanGrant(r.pool.QueryRow(ctx,
		`INSERT INTO device_sharing_grants (owner_account_id, device_id, grantee_account_id, capability)
		 SELECT d.account_id, d.id, $3, $4
		 FROM devices d
		 WHERE d.account_id::text = $1 AND d.id::text = $2 AND d.revoked_at IS NULL
		 ON CONFLICT DO NOTHING
		 RETURNING id::text, device_id::text, owner_account_id::text, grantee_account_id::text, capability, created_at, revoked_at, line_id::text`,
		ownerAccountID, deviceID, granteeAccountID, string(capability)))
	if err == nil {
		return grant, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return SharingGrant{}, fmt.Errorf("create sharing grant: %w", err)
	}
	var deviceExists bool
	if err := r.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM devices WHERE account_id::text = $1 AND id::text = $2 AND revoked_at IS NULL)`,
		ownerAccountID, deviceID).Scan(&deviceExists); err != nil {
		return SharingGrant{}, fmt.Errorf("check grant device: %w", err)
	}
	if !deviceExists {
		return SharingGrant{}, ErrNotFound
	}
	return SharingGrant{}, ErrGrantExists
}

func (r *PostgresRepository) CreateLineGrant(ctx context.Context, ownerAccountID, deviceID, lineID, granteeAccountID string, capability Capability) (SharingGrant, error) {
	ownerAccountID, deviceID, lineID, granteeAccountID = strings.TrimSpace(ownerAccountID), strings.TrimSpace(deviceID), strings.TrimSpace(lineID), strings.TrimSpace(granteeAccountID)
	if ownerAccountID == "" || deviceID == "" || lineID == "" || granteeAccountID == "" || ownerAccountID == granteeAccountID {
		return SharingGrant{}, ErrInvalidInput
	}
	if !capability.Valid() {
		return SharingGrant{}, ErrInvalidCapability
	}
	var granteeExists bool
	if err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM accounts WHERE id::text = $1 AND status = 'active')`, granteeAccountID).Scan(&granteeExists); err != nil {
		return SharingGrant{}, fmt.Errorf("validate grantee account: %w", err)
	}
	if !granteeExists {
		return SharingGrant{}, ErrInvalidInput
	}
	grant, err := scanGrant(r.pool.QueryRow(ctx,
		`INSERT INTO device_sharing_grants (owner_account_id, device_id, line_id, grantee_account_id, capability)
		 SELECT d.account_id, d.id, l.id, $4, $5
		 FROM devices d
		 JOIN device_lines l ON l.device_id = d.id AND l.owner_account_id = d.account_id
		 WHERE d.account_id::text = $1 AND d.id::text = $2 AND l.id::text = $3
		   AND d.revoked_at IS NULL AND l.status = 'active' AND l.disabled_at IS NULL
		 ON CONFLICT DO NOTHING
		 RETURNING id::text, device_id::text, owner_account_id::text, grantee_account_id::text, capability, created_at, revoked_at, line_id::text`,
		ownerAccountID, deviceID, lineID, granteeAccountID, string(capability)))
	if err == nil {
		return grant, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return SharingGrant{}, fmt.Errorf("create line sharing grant: %w", err)
	}
	var lineExists bool
	if err := r.pool.QueryRow(ctx,
		`SELECT EXISTS (
			SELECT 1 FROM device_lines l JOIN devices d ON d.id = l.device_id AND d.account_id = l.owner_account_id
			WHERE l.owner_account_id::text = $1 AND l.device_id::text = $2 AND l.id::text = $3
			  AND l.status = 'active' AND l.disabled_at IS NULL AND d.revoked_at IS NULL
		)`, ownerAccountID, deviceID, lineID).Scan(&lineExists); err != nil {
		return SharingGrant{}, fmt.Errorf("check line for sharing grant: %w", err)
	}
	if !lineExists {
		return SharingGrant{}, ErrLineNotFound
	}
	return SharingGrant{}, ErrGrantExists
}

func (r *PostgresRepository) ListLineGrants(ctx context.Context, ownerAccountID, deviceID, lineID string) ([]SharingGrant, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id::text, device_id::text, owner_account_id::text, grantee_account_id::text, capability, created_at, revoked_at, line_id::text
		 FROM device_sharing_grants
		 WHERE owner_account_id::text = $1 AND device_id::text = $2 AND line_id::text = $3
		 ORDER BY created_at DESC, id`,
		strings.TrimSpace(ownerAccountID), strings.TrimSpace(deviceID), strings.TrimSpace(lineID))
	if err != nil {
		return nil, fmt.Errorf("list line sharing grants: %w", err)
	}
	defer rows.Close()
	grants := make([]SharingGrant, 0)
	for rows.Next() {
		grant, scanErr := scanGrant(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan line sharing grant: %w", scanErr)
		}
		grants = append(grants, grant)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate line sharing grants: %w", err)
	}
	return grants, nil
}

func (r *PostgresRepository) ListGrants(ctx context.Context, ownerAccountID, deviceID string) ([]SharingGrant, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id::text, device_id::text, owner_account_id::text, grantee_account_id::text, capability, created_at, revoked_at, line_id::text
		 FROM device_sharing_grants
		 WHERE owner_account_id::text = $1 AND device_id::text = $2
		 ORDER BY created_at DESC, id`,
		strings.TrimSpace(ownerAccountID), strings.TrimSpace(deviceID))
	if err != nil {
		return nil, fmt.Errorf("list sharing grants: %w", err)
	}
	defer rows.Close()
	grants := make([]SharingGrant, 0)
	for rows.Next() {
		var grant SharingGrant
		var capability string
		if err := rows.Scan(
			&grant.ID,
			&grant.DeviceID,
			&grant.OwnerAccountID,
			&grant.GranteeAccountID,
			&capability,
			&grant.CreatedAt,
			&grant.RevokedAt,
			&grant.LineID,
		); err != nil {
			return nil, fmt.Errorf("scan sharing grant: %w", err)
		}
		grant.Capability = Capability(capability)
		grants = append(grants, grant)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sharing grants: %w", err)
	}
	return grants, nil
}

func (r *PostgresRepository) RevokeGrant(ctx context.Context, ownerAccountID, grantID string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE device_sharing_grants
		 SET revoked_at = COALESCE(revoked_at, now())
		 WHERE owner_account_id::text = $1 AND id::text = $2`,
		strings.TrimSpace(ownerAccountID), strings.TrimSpace(grantID))
	if err != nil {
		return fmt.Errorf("revoke sharing grant: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrGrantNotFound
	}
	return nil
}

func (r *PostgresRepository) HasCapability(ctx context.Context, accountID, deviceID string, capability Capability) (bool, error) {
	if !capability.Valid() {
		return false, ErrInvalidCapability
	}
	var allowed bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS (
			SELECT 1
			FROM device_sharing_grants g
			JOIN devices d ON d.id = g.device_id AND d.account_id = g.owner_account_id
			JOIN accounts grantee ON grantee.id = g.grantee_account_id AND grantee.status = 'active'
			JOIN accounts owner ON owner.id = g.owner_account_id AND owner.status = 'active'
			WHERE g.grantee_account_id::text = $1 AND g.device_id::text = $2
			  AND g.capability = $3 AND g.line_id IS NULL AND g.revoked_at IS NULL AND d.revoked_at IS NULL
		)`,
		strings.TrimSpace(accountID), strings.TrimSpace(deviceID), string(capability)).Scan(&allowed)
	if err != nil {
		return false, fmt.Errorf("authorize device capability: %w", err)
	}
	return allowed, nil
}

func scanGrant(row pgx.Row) (SharingGrant, error) {
	var grant SharingGrant
	var capability string
	err := row.Scan(
		&grant.ID,
		&grant.DeviceID,
		&grant.OwnerAccountID,
		&grant.GranteeAccountID,
		&capability,
		&grant.CreatedAt,
		&grant.RevokedAt,
		&grant.LineID,
	)
	if err != nil {
		return SharingGrant{}, err
	}
	grant.Capability = Capability(capability)
	return grant, nil
}
