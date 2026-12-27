package device

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

var (
	ErrInvalidEnrollment = errors.New("invalid or expired enrollment token")
	ErrInvalidCredential = errors.New("invalid device credential")
	ErrDeviceRevoked     = errors.New("device is revoked")
	ErrNotFound          = errors.New("device not found")
	ErrInvalidInput        = errors.New("invalid input")
	ErrPresenceSessionLost = errors.New("gateway presence session is no longer active")
)

const (
	DefaultEnrollmentTTL = 10 * time.Minute
	MaxEnrollmentTTL     = 15 * time.Minute
)

type PresenceState string

const (
	PresenceOffline PresenceState = "offline"
	PresenceOnline  PresenceState = "online"
)

type CapabilityReport struct {
	SMS   bool `json:"sms"`
	Voice bool `json:"voice"`
	Data  bool `json:"data"`
}

type Device struct {
	ID                   string            `json:"id"`
	AccountID            string            `json:"account_id"`
	Name                 string            `json:"name"`
	CreatedAt            time.Time         `json:"created_at"`
	LastSeenAt           time.Time         `json:"last_seen_at,omitempty"`
	RevokedAt            time.Time         `json:"revoked_at,omitempty"`
	PresenceState        PresenceState     `json:"presence_state"`
	ReportedCapabilities CapabilityReport  `json:"reported_capabilities"`
	PresenceUpdatedAt    *time.Time        `json:"presence_updated_at,omitempty"`
}

type enrollment struct {
	accountID string
	expiresAt time.Time
}

type Registry struct {
	mu          sync.RWMutex
	enrollments map[[32]byte]enrollment
	devices     map[string]Device
	credentials map[[32]byte]string
	now         func() time.Time
}

func NewRegistry() *Registry {
	return &Registry{
		enrollments: make(map[[32]byte]enrollment),
		devices:     make(map[string]Device),
		credentials: make(map[[32]byte]string),
		now:         time.Now,
	}
}

// IssueEnrollment creates a high-entropy, short-lived, single-use token.
// Only its SHA-256 digest is retained by the registry.
func (r *Registry) IssueEnrollment(accountID string, ttl time.Duration) (string, time.Time, error) {
	accountID = strings.TrimSpace(accountID)
	if accountID == "" || ttl <= 0 || ttl > MaxEnrollmentTTL {
		return "", time.Time{}, ErrInvalidInput
	}
	token, err := randomSecret(32)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("generate enrollment token: %w", err)
	}
	expiresAt := r.now().Add(ttl)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.enrollments[digest(token)] = enrollment{accountID: accountID, expiresAt: expiresAt}
	return token, expiresAt, nil
}

// Enroll consumes a valid token exactly once and returns a new device credential.
// The plaintext credential is returned only to the enrolling gateway.
func (r *Registry) Enroll(token, name string) (Device, string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 100 || token == "" {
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

	r.mu.Lock()
	defer r.mu.Unlock()
	key := digest(token)
	record, ok := r.enrollments[key]
	if !ok || !r.now().Before(record.expiresAt) {
		delete(r.enrollments, key)
		return Device{}, "", ErrInvalidEnrollment
	}
	delete(r.enrollments, key)

	now := r.now().UTC()
	device := Device{ID: deviceID, AccountID: record.accountID, Name: name, CreatedAt: now, PresenceState: PresenceOffline}
	r.devices[device.ID] = device
	r.credentials[digest(credential)] = device.ID
	return device, credential, nil
}

// Authenticate validates a device credential and updates its last-seen timestamp.
func (r *Registry) Authenticate(credential string) (Device, error) {
	if credential == "" {
		return Device{}, ErrInvalidCredential
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	deviceID, ok := r.credentials[digest(credential)]
	if !ok {
		return Device{}, ErrInvalidCredential
	}
	device, ok := r.devices[deviceID]
	if !ok {
		return Device{}, ErrInvalidCredential
	}
	if !device.RevokedAt.IsZero() {
		return Device{}, ErrDeviceRevoked
	}
	device.LastSeenAt = r.now().UTC()
	r.devices[deviceID] = device
	return device, nil
}

// RotateCredential invalidates the old credential before returning its replacement.
func (r *Registry) RotateCredential(current string) (string, error) {
	if current == "" {
		return "", ErrInvalidCredential
	}
	replacement, err := randomSecret(32)
	if err != nil {
		return "", fmt.Errorf("generate replacement credential: %w", err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	oldKey := digest(current)
	deviceID, ok := r.credentials[oldKey]
	if !ok {
		return "", ErrInvalidCredential
	}
	device := r.devices[deviceID]
	if !device.RevokedAt.IsZero() {
		return "", ErrDeviceRevoked
	}
	delete(r.credentials, oldKey)
	r.credentials[digest(replacement)] = deviceID
	return replacement, nil
}

// Revoke removes the active credential and marks the account-owned device revoked.
func (r *Registry) Revoke(accountID, deviceID string) error {
	accountID = strings.TrimSpace(accountID)
	r.mu.Lock()
	defer r.mu.Unlock()
	device, ok := r.devices[deviceID]
	if !ok || device.AccountID != accountID {
		return ErrNotFound
	}
	if device.RevokedAt.IsZero() {
		device.RevokedAt = r.now().UTC()
		r.devices[deviceID] = device
		for key, id := range r.credentials {
			if id == deviceID {
				delete(r.credentials, key)
			}
		}
	}
	return nil
}

func (r *Registry) Get(accountID, deviceID string) (Device, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	device, ok := r.devices[deviceID]
	if !ok || device.AccountID != strings.TrimSpace(accountID) {
		return Device{}, ErrNotFound
	}
	return device, nil
}

func randomSecret(size int) (string, error) {
	raw := make([]byte, size)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func randomID() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(raw)
	return encoded[:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:], nil
}

func digest(value string) [32]byte {
	return sha256.Sum256([]byte(value))
}
