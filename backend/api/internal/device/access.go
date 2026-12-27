package device

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type AccessCapabilities struct {
	SMS   bool `json:"sms"`
	Voice bool `json:"voice"`
	Data  bool `json:"data"`
}

type AccessibleLine struct {
	Line                  Line               `json:"line"`
	GrantedCapabilities   AccessCapabilities `json:"granted_capabilities"`
	AvailableCapabilities AccessCapabilities `json:"available_capabilities"`
}

type AccessibleDevice struct {
	Device                Device             `json:"device"`
	IsOwner               bool               `json:"is_owner"`
	GrantedCapabilities   AccessCapabilities `json:"granted_capabilities"`
	AvailableCapabilities AccessCapabilities `json:"available_capabilities"`
	Lines                 []AccessibleLine   `json:"lines"`
}

func (r *PostgresRepository) ListAccessible(ctx context.Context, accountID string) ([]AccessibleDevice, error) {
	accountID = strings.TrimSpace(accountID)
	if accountID == "" {
		return nil, ErrInvalidInput
	}
	rows, err := r.pool.Query(ctx, "SELECT d.id::text,d.account_id::text,d.name,d.created_at,d.last_seen_at,d.revoked_at,CASE WHEN d.presence_state='online' AND d.presence_expires_at>now() THEN 'online' ELSE 'offline' END,d.reported_capabilities,d.presence_updated_at,(d.account_id::text=$1) FROM devices d WHERE d.revoked_at IS NULL AND (d.account_id::text=$1 OR EXISTS (SELECT 1 FROM device_sharing_grants g JOIN accounts a ON a.id=g.grantee_account_id AND a.status='active' JOIN accounts o ON o.id=g.owner_account_id AND o.status='active' WHERE g.device_id=d.id AND g.owner_account_id=d.account_id AND g.grantee_account_id::text=$1 AND g.revoked_at IS NULL)) ORDER BY d.created_at DESC,d.id", accountID)
	if err != nil {
		return nil, fmt.Errorf("list accessible gateways: %w", err)
	}
	defer rows.Close()
	result := make([]AccessibleDevice, 0)
	for rows.Next() {
		var item AccessibleDevice
		var lastSeen, revoked, updated *time.Time
		var state string
		var report []byte
		if err := rows.Scan(&item.Device.ID, &item.Device.AccountID, &item.Device.Name, &item.Device.CreatedAt, &lastSeen, &revoked, &state, &report, &updated, &item.IsOwner); err != nil {
			return nil, fmt.Errorf("scan accessible gateway: %w", err)
		}
		if lastSeen != nil {
			item.Device.LastSeenAt = *lastSeen
		}
		if revoked != nil {
			item.Device.RevokedAt = *revoked
		}
		item.Device.PresenceState = PresenceState(state)
		item.Device.PresenceUpdatedAt = updated
		if err := json.Unmarshal(report, &item.Device.ReportedCapabilities); err != nil {
			return nil, fmt.Errorf("decode capabilities: %w", err)
		}
		if item.IsOwner {
			item.GrantedCapabilities = AccessCapabilities{SMS: true, Voice: true, Data: true}
		} else {
			item.GrantedCapabilities, err = r.readAccessCapabilities(ctx, accountID, item.Device.ID, "")
			if err != nil {
				return nil, err
			}
		}
		item.AvailableCapabilities = capabilityIntersection(item.GrantedCapabilities, item.Device.ReportedCapabilities)
		item.Lines, err = r.readAccessibleLines(ctx, accountID, item.Device, item.IsOwner, item.GrantedCapabilities)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate accessible gateways: %w", err)
	}
	return result, nil
}

func (r *PostgresRepository) readAccessibleLines(ctx context.Context, accountID string, gateway Device, owner bool, gatewayCaps AccessCapabilities) ([]AccessibleLine, error) {
	rows, err := r.pool.Query(ctx, "SELECT id::text,device_id::text,owner_account_id::text,label,kind,status,created_at,updated_at,disabled_at FROM device_lines WHERE device_id::text=$1 AND owner_account_id::text=$2 ORDER BY created_at,id", gateway.ID, gateway.AccountID)
	if err != nil {
		return nil, fmt.Errorf("list accessible lines: %w", err)
	}
	defer rows.Close()
	result := make([]AccessibleLine, 0)
	for rows.Next() {
		line, scanErr := scanLine(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		caps := gatewayCaps
		if !owner {
			caps, err = r.readAccessCapabilities(ctx, accountID, gateway.ID, line.ID)
			if err != nil {
				return nil, err
			}
		}
		if line.Status == LineStatusDisabled {
			caps = AccessCapabilities{}
		}
		result = append(result, AccessibleLine{Line: line, GrantedCapabilities: caps, AvailableCapabilities: capabilityIntersection(caps, gateway.ReportedCapabilities)})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *PostgresRepository) readAccessCapabilities(ctx context.Context, accountID, deviceID, lineID string) (AccessCapabilities, error) {
	rows, err := r.pool.Query(ctx, "SELECT DISTINCT g.capability FROM device_sharing_grants g JOIN devices d ON d.id=g.device_id AND d.account_id=g.owner_account_id JOIN accounts a ON a.id=g.grantee_account_id AND a.status='active' JOIN accounts o ON o.id=g.owner_account_id AND o.status='active' WHERE g.device_id::text=$2 AND g.grantee_account_id::text=$1 AND g.revoked_at IS NULL AND (g.line_id IS NULL OR ($3<>'' AND g.line_id::text=$3)) AND d.revoked_at IS NULL ORDER BY g.capability", accountID, deviceID, lineID)
	if err != nil {
		return AccessCapabilities{}, fmt.Errorf("read access capabilities: %w", err)
	}
	defer rows.Close()
	var caps AccessCapabilities
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return caps, err
		}
		switch Capability(c) {
		case CapabilitySMS:
			caps.SMS = true
		case CapabilityVoice:
			caps.Voice = true
		case CapabilityData:
			caps.Data = true
		}
	}
	if err := rows.Err(); err != nil {
		return caps, err
	}
	return caps, nil
}

func capabilityIntersection(g AccessCapabilities, r CapabilityReport) AccessCapabilities {
	return AccessCapabilities{SMS: g.SMS && r.SMS, Voice: g.Voice && r.Voice, Data: g.Data && r.Data}
}
