package device

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type Capability string

const (
	CapabilitySMS   Capability = "sms"
	CapabilityVoice Capability = "voice"
	CapabilityData  Capability = "data"
)

type AccessGrant struct {
	ID               string       `json:"id"`
	DeviceID         string       `json:"device_id"`
	OwnerAccountID   string       `json:"owner_account_id"`
	GranteeAccountID string       `json:"grantee_account_id"`
	Capabilities     []Capability `json:"capabilities"`
	CreatedAt        time.Time    `json:"created_at"`
	ExpiresAt        *time.Time   `json:"expires_at,omitempty"`
	RevokedAt        *time.Time   `json:"revoked_at,omitempty"`
}

func validateCapabilities(capabilities []Capability) ([]Capability, error) {
	if len(capabilities) == 0 || len(capabilities) > 3 {
		return nil, ErrInvalidInput
	}
	seen := make(map[Capability]struct{}, len(capabilities))
	clean := make([]Capability, 0, len(capabilities))
	for _, capability := range capabilities {
		capability = Capability(strings.ToLower(strings.TrimSpace(string(capability))))
		switch capability {
		case CapabilitySMS, CapabilityVoice, CapabilityData:
		default:
			return nil, ErrInvalidInput
		}
		if _, exists := seen[capability]; exists {
			return nil, ErrInvalidInput
		}
		seen[capability] = struct{}{}
		clean = append(clean, capability)
	}
	return clean, nil
}

func (r *PostgresRepository) CreateGrant(ctx context.Context, ownerAccountID, deviceID, granteeAccountID string, capabilities []Capability, expiresAt *time.Time) (AccessGrant, error) {
	ownerAccountID = strings.TrimSpace(ownerAccountID)
	granteeAccountID = strings.TrimSpace(granteeAccountID)
	deviceID = strings.TrimSpace(deviceID)
	if ownerAccountID == "" || granteeAccountID == "" || deviceID == "" || ownerAccountID == granteeAccountID {
		return AccessGrant{}, ErrInvalidInput
	}
	clean, err := validateCapabilities(capabilities)
	if err != nil {
		return AccessGrant{}, err
	}
	if expiresAt != nil && !expiresAt.After(time.Now()) {
		return AccessGrant{}, ErrInvalidInput
	}

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return AccessGrant{}, fmt.Errorf("begin grant transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Expired grants no longer reserve the active owner/device/recipient tuple.
	_, err = tx.Exec(ctx,
		`UPDATE device_access_grants SET revoked_at = now()
		 WHERE device_id = $1 AND grantee_account_id = $2
		   AND revoked_at IS NULL AND expires_at IS NOT NULL AND expires_at <= now()`,
		deviceID, granteeAccountID)
	if err != nil {
		return AccessGrant{}, fmt.Errorf("expire prior grants: %w", err)
	}

	var grant AccessGrant
	err = tx.QueryRow(ctx,
		`INSERT INTO device_access_grants (device_id, owner_account_id, grantee_account_id, expires_at)
		 SELECT id, account_id, $3, $4 FROM devices
		 WHERE id = $1 AND account_id = $2 AND revoked_at IS NULL
		 RETURNING id::text, device_id::text, owner_account_id::text, grantee_account_id::text, created_at, expires_at, revoked_at`,
		deviceID, ownerAccountID, granteeAccountID, expiresAt).Scan(
		&grant.ID, &grant.DeviceID, &grant.OwnerAccountID, &grant.GranteeAccountID,
		&grant.CreatedAt, &grant.ExpiresAt, &grant.RevokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return AccessGrant{}, ErrNotFound
	}
	if err != nil {
		return AccessGrant{}, fmt.Errorf("create access grant: %w", err)
	}
	for _, capability := range clean {
		if _, err := tx.Exec(ctx,
			`INSERT INTO device_access_grant_capabilities (grant_id, capability) VALUES ($1, $2)`,
			grant.ID, string(capability)); err != nil {
			return AccessGrant{}, fmt.Errorf("create grant capability: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return AccessGrant{}, fmt.Errorf("commit access grant: %w", err)
	}
	grant.Capabilities = clean
	return grant, nil
}

func (r *PostgresRepository) ListGrants(ctx context.Context, ownerAccountID, deviceID string) ([]AccessGrant, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT g.id::text, g.device_id::text, g.owner_account_id::text, g.grantee_account_id::text,
		        g.created_at, g.expires_at, g.revoked_at,
		        COALESCE(array_agg(c.capability ORDER BY c.capability) FILTER (WHERE c.capability IS NOT NULL), ARRAY[]::text[])
		 FROM device_access_grants g
	 LEFT JOIN device_access_grant_capabilities c ON c.grant_id = g.id
	 WHERE g.owner_account_id = $1 AND g.device_id = $2
	 GROUP BY g.id
	 ORDER BY g.created_at DESC, g.id`, ownerAccountID, deviceID)
	if err != nil {
		return nil, fmt.Errorf("list access grants: %w", err)
	}
	defer rows.Close()

	grants := make([]AccessGrant, 0)
	for rows.Next() {
		var grant AccessGrant
		var capabilities []string
		if err := rows.Scan(&grant.ID, &grant.DeviceID, &grant.OwnerAccountID, &grant.GranteeAccountID,
			&grant.CreatedAt, &grant.ExpiresAt, &grant.RevokedAt, &capabilities); err != nil {
			return nil, fmt.Errorf("scan access grant: %w", err)
		}
		grant.Capabilities = make([]Capability, 0, len(capabilities))
		for _, capability := range capabilities {
			grant.Capabilities = append(grant.Capabilities, Capability(capability))
		}
		grants = append(grants, grant)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate access grants: %w", err)
	}
	return grants, nil
}

func (r *PostgresRepository) RevokeGrant(ctx context.Context, ownerAccountID, deviceID, grantID string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE device_access_grants SET revoked_at = COALESCE(revoked_at, now())
		 WHERE id = $1 AND device_id = $2 AND owner_account_id = $3`,
		grantID, deviceID, ownerAccountID)
	if err != nil {
		return fmt.Errorf("revoke access grant: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) HasCapability(ctx context.Context, granteeAccountID, deviceID string, capability Capability) (bool, error) {
	clean, err := validateCapabilities([]Capability{capability})
	if err != nil {
		return false, err
	}
	var allowed bool
	err = r.pool.QueryRow(ctx,
		`SELECT EXISTS (
		 SELECT 1 FROM device_access_grants g
		 JOIN devices d ON d.id = g.device_id AND d.revoked_at IS NULL
		 JOIN device_access_grant_capabilities c ON c.grant_id = g.id
		 WHERE g.device_id = $1 AND g.grantee_account_id = $2
		   AND g.revoked_at IS NULL AND (g.expires_at IS NULL OR g.expires_at > now())
		   AND c.capability = $3
		)`, deviceID, granteeAccountID, string(clean[0])).Scan(&allowed)
	if err != nil {
		return false, fmt.Errorf("check device capability: %w", err)
	}
	return allowed, nil
}
