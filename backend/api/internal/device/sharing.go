package device

import (
	"errors"
	"time"
)

type Capability string

const (
	CapabilitySMS   Capability = "sms"
	CapabilityVoice Capability = "voice"
	CapabilityData  Capability = "data"
)

var (
	ErrInvalidCapability = errors.New("invalid capability")
	ErrGrantExists       = errors.New("active sharing grant already exists")
	ErrGrantNotFound     = errors.New("sharing grant not found")
)

func (c Capability) Valid() bool {
	switch c {
	case CapabilitySMS, CapabilityVoice, CapabilityData:
		return true
	default:
		return false
	}
}

type SharingGrant struct {
	ID               string     `json:"id"`
	DeviceID         string     `json:"device_id"`
	LineID           *string    `json:"line_id,omitempty"`
	OwnerAccountID   string     `json:"owner_account_id"`
	GranteeAccountID string     `json:"grantee_account_id"`
	Capability       Capability `json:"capability"`
	CreatedAt        time.Time  `json:"created_at"`
	RevokedAt        *time.Time `json:"revoked_at,omitempty"`
}
