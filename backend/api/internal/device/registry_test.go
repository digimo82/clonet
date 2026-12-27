package device

import (
	"errors"
	"testing"
	"time"
)

func newTestRegistry() *Registry {
	r := NewRegistry()
	r.now = func() time.Time { return time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC) }
	return r
}

func issueAndEnroll(t *testing.T, r *Registry, accountID string) (Device, string) {
	t.Helper()
	token, _, err := r.IssueEnrollment(accountID, DefaultEnrollmentTTL)
	if err != nil {
		t.Fatalf("IssueEnrollment() error = %v", err)
	}
	device, credential, err := r.Enroll(token, "Gateway test")
	if err != nil {
		t.Fatalf("Enroll() error = %v", err)
	}
	return device, credential
}

func TestEnrollmentIsSingleUse(t *testing.T) {
	r := newTestRegistry()
	token, _, err := r.IssueEnrollment("account-a", DefaultEnrollmentTTL)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.Enroll(token, "Gateway"); err != nil {
		t.Fatalf("first enrollment failed: %v", err)
	}
	if _, _, err := r.Enroll(token, "Second gateway"); !errors.Is(err, ErrInvalidEnrollment) {
		t.Fatalf("second enrollment error = %v, want ErrInvalidEnrollment", err)
	}
}

func TestEnrollmentExpires(t *testing.T) {
	r := newTestRegistry()
	token, _, err := r.IssueEnrollment("account-a", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	r.now = func() time.Time { return time.Date(2026, 12, 27, 12, 1, 0, 0, time.UTC) }
	if _, _, err := r.Enroll(token, "Gateway"); !errors.Is(err, ErrInvalidEnrollment) {
		t.Fatalf("Enroll() error = %v, want ErrInvalidEnrollment", err)
	}
}

func TestEnrollmentRejectsInvalidTTLAndAccount(t *testing.T) {
	r := newTestRegistry()
	for _, tc := range []struct {
		account string
		ttl     time.Duration
	}{
		{"", time.Minute},
		{"account-a", 0},
		{"account-a", MaxEnrollmentTTL + time.Second},
	} {
		if _, _, err := r.IssueEnrollment(tc.account, tc.ttl); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("IssueEnrollment(%q, %s) error = %v, want ErrInvalidInput", tc.account, tc.ttl, err)
		}
	}
}

func TestCredentialRotationInvalidatesPreviousCredential(t *testing.T) {
	r := newTestRegistry()
	_, oldCredential := issueAndEnroll(t, r, "account-a")
	newCredential, err := r.RotateCredential(oldCredential)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Authenticate(oldCredential); !errors.Is(err, ErrInvalidCredential) {
		t.Fatalf("old credential authentication error = %v", err)
	}
	if _, err := r.Authenticate(newCredential); err != nil {
		t.Fatalf("new credential authentication failed: %v", err)
	}
}

func TestRevocationInvalidatesCredentialAndIsAccountScoped(t *testing.T) {
	r := newTestRegistry()
	device, credential := issueAndEnroll(t, r, "account-a")
	if err := r.Revoke("account-b", device.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-account revoke error = %v, want ErrNotFound", err)
	}
	if _, err := r.Authenticate(credential); err != nil {
		t.Fatalf("credential should remain active: %v", err)
	}
	if err := r.Revoke("account-a", device.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Authenticate(credential); !errors.Is(err, ErrInvalidCredential) {
		t.Fatalf("revoked credential authentication error = %v", err)
	}
	if _, err := r.Get("account-b", device.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-account lookup error = %v, want ErrNotFound", err)
	}
}

func TestDeviceNameValidation(t *testing.T) {
	r := newTestRegistry()
	token, _, err := r.IssueEnrollment("account-a", DefaultEnrollmentTTL)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.Enroll(token, "  "); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Enroll() error = %v, want ErrInvalidInput", err)
	}
	// Invalid input must not consume a valid enrollment token.
	if _, _, err := r.Enroll(token, "Valid gateway"); err != nil {
		t.Fatalf("valid retry failed: %v", err)
	}
}

func TestConcurrentEnrollmentConsumesTokenOnce(t *testing.T) {
	r := newTestRegistry()
	token, _, err := r.IssueEnrollment("account-a", DefaultEnrollmentTTL)
	if err != nil {
		t.Fatal(err)
	}

	const attempts = 12
	results := make(chan error, attempts)
	for i := 0; i < attempts; i++ {
		go func() {
			_, _, enrollErr := r.Enroll(token, "Concurrent gateway")
			results <- enrollErr
		}()
	}

	successes := 0
	for i := 0; i < attempts; i++ {
		if err := <-results; err == nil {
			successes++
		} else if !errors.Is(err, ErrInvalidEnrollment) {
			t.Fatalf("unexpected enrollment error: %v", err)
		}
	}
	if successes != 1 {
		t.Fatalf("successful enrollments = %d, want exactly 1", successes)
	}
}
