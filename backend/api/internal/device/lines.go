package device

import (
    "context"
    "errors"
    "fmt"
    "strings"
    "time"

    "github.com/jackc/pgx/v5"
)

type LineKind string
const (
    LineKindPhysicalSIM LineKind = "physical_sim"
    LineKindESIM LineKind = "esim"
)
func (k LineKind) Valid() bool { return k == LineKindPhysicalSIM || k == LineKindESIM }

type LineStatus string
const (
    LineStatusActive LineStatus = "active"
    LineStatusDisabled LineStatus = "disabled"
)
func (s LineStatus) Valid() bool { return s == LineStatusActive || s == LineStatusDisabled }

type Line struct {
    ID string `json:"id"`
    DeviceID string `json:"device_id"`
    OwnerAccountID string `json:"owner_account_id"`
    Label string `json:"label"`
    Kind LineKind `json:"kind"`
    Status LineStatus `json:"status"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
    DisabledAt *time.Time `json:"disabled_at,omitempty"`
}

var ErrLineNotFound = errors.New("line not found")

func (r *PostgresRepository) CreateLine(ctx context.Context, ownerID, deviceID, label string, kind LineKind) (Line, error) {
    ownerID, deviceID, label = strings.TrimSpace(ownerID), strings.TrimSpace(deviceID), strings.TrimSpace(label)
    if ownerID == "" || deviceID == "" || label == "" || len(label) > 80 || !kind.Valid() {
        return Line{}, ErrInvalidInput
    }
    line, err := scanLine(r.pool.QueryRow(ctx,
        `INSERT INTO device_lines (owner_account_id, device_id, label, kind)
         SELECT d.account_id, d.id, $3, $4
         FROM devices d
         WHERE d.account_id::text = $1 AND d.id::text = $2 AND d.revoked_at IS NULL
         RETURNING id::text, device_id::text, owner_account_id::text, label, kind, status, created_at, updated_at, disabled_at`,
        ownerID, deviceID, label, string(kind)))
    if errors.Is(err, pgx.ErrNoRows) { return Line{}, ErrNotFound }
    if err != nil { return Line{}, fmt.Errorf("create line: %w", err) }
    return line, nil
}

func (r *PostgresRepository) ListLines(ctx context.Context, ownerID, deviceID string) ([]Line, error) {
    ownerID, deviceID = strings.TrimSpace(ownerID), strings.TrimSpace(deviceID)
    rows, err := r.pool.Query(ctx,
        `SELECT id::text, device_id::text, owner_account_id::text, label, kind, status, created_at, updated_at, disabled_at
         FROM device_lines WHERE owner_account_id::text = $1 AND device_id::text = $2
         ORDER BY created_at, id`, ownerID, deviceID)
    if err != nil { return nil, fmt.Errorf("list lines: %w", err) }
    defer rows.Close()
    result := make([]Line, 0)
    for rows.Next() {
        line, scanErr := scanLine(rows)
        if scanErr != nil { return nil, fmt.Errorf("scan line: %w", scanErr) }
        result = append(result, line)
    }
    if err := rows.Err(); err != nil { return nil, fmt.Errorf("iterate lines: %w", err) }
    return result, nil
}

func (r *PostgresRepository) SetLineStatus(ctx context.Context, ownerID, deviceID, lineID string, status LineStatus) (Line, error) {
    ownerID, deviceID, lineID = strings.TrimSpace(ownerID), strings.TrimSpace(deviceID), strings.TrimSpace(lineID)
    if ownerID == "" || deviceID == "" || lineID == "" || !status.Valid() { return Line{}, ErrInvalidInput }
    line, err := scanLine(r.pool.QueryRow(ctx,
        `UPDATE device_lines
         SET status = $4, disabled_at = CASE WHEN $4 = 'disabled' THEN COALESCE(disabled_at, now()) ELSE NULL END,
             updated_at = now()
         WHERE owner_account_id::text = $1 AND device_id::text = $2 AND id::text = $3
         RETURNING id::text, device_id::text, owner_account_id::text, label, kind, status, created_at, updated_at, disabled_at`,
        ownerID, deviceID, lineID, string(status)))
    if errors.Is(err, pgx.ErrNoRows) { return Line{}, ErrLineNotFound }
    if err != nil { return Line{}, fmt.Errorf("update line status: %w", err) }
    return line, nil
}

func scanLine(row pgx.Row) (Line, error) {
    var line Line
    var kind, status string
    err := row.Scan(&line.ID, &line.DeviceID, &line.OwnerAccountID, &line.Label, &kind, &status,
        &line.CreatedAt, &line.UpdatedAt, &line.DisabledAt)
    if err != nil { return Line{}, err }
    line.Kind, line.Status = LineKind(kind), LineStatus(status)
    return line, nil
}

// HasLineCapability accepts either a gateway-wide grant (line_id IS NULL) or
// a grant explicitly scoped to this line. Disabled lines never authorize access.
func (r *PostgresRepository) HasLineCapability(ctx context.Context, accountID, deviceID, lineID string, capability Capability) (bool, error) {
    if !capability.Valid() { return false, ErrInvalidCapability }
    var allowed bool
    err := r.pool.QueryRow(ctx,
        `SELECT EXISTS (
            SELECT 1 FROM device_lines l
            JOIN devices d ON d.id = l.device_id AND d.account_id = l.owner_account_id
            JOIN accounts grantee ON grantee.id = $1 AND grantee.status = 'active'
            JOIN accounts owner ON owner.id = l.owner_account_id AND owner.status = 'active'
            WHERE l.id::text = $3 AND l.device_id::text = $2
              AND l.status = 'active' AND l.disabled_at IS NULL AND d.revoked_at IS NULL
              AND (
                EXISTS (SELECT 1 FROM device_sharing_grants g
                    WHERE g.device_id = d.id AND g.owner_account_id = d.account_id
                      AND g.grantee_account_id = grantee.id AND g.capability = $4
                      AND g.line_id IS NULL AND g.revoked_at IS NULL)
                OR EXISTS (SELECT 1 FROM device_sharing_grants g
                    WHERE g.device_id = d.id AND g.owner_account_id = d.account_id
                      AND g.grantee_account_id = grantee.id AND g.capability = $4
                      AND g.line_id = l.id AND g.revoked_at IS NULL)
              )
        )`,
        strings.TrimSpace(accountID), strings.TrimSpace(deviceID), strings.TrimSpace(lineID), string(capability)).Scan(&allowed)
    if err != nil { return false, fmt.Errorf("authorize line capability: %w", err) }
    return allowed, nil
}
