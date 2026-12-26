package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/digimo82/clonet/backend/api/internal/device"

	"github.com/digimo82/clonet/backend/api/internal/identity"
)

type testVerifier struct{}

func (testVerifier) Verify(context.Context, string) (identity.ExternalIdentity, error) {
	return identity.ExternalIdentity{Issuer: "https://issuer.example", Subject: "subject-1"}, nil
}

type testAccounts struct{}

func (testAccounts) ResolveAccount(context.Context, string, string) (string, error) {
	return "account-123", nil
}

func TestHealthEndpoint(t *testing.T) {
	handler := NewHandler(slog.New(slog.NewTextHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Fatalf("Content-Type = %q", got)
	}
	if body := strings.TrimSpace(rec.Body.String()); body != `{"status":"ok"}` {
		t.Fatalf("body = %q", body)
	}
}

func TestMetadataEndpoint(t *testing.T) {
	handler := NewHandler(slog.New(slog.NewTextHandler(io.Discard, nil)))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/meta", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"api_version":"v1"`) {
		t.Fatalf("unexpected response: %d %s", rec.Code, rec.Body.String())
	}
}

func TestCurrentUserRequiresAuthentication(t *testing.T) {
	handler := NewHandler(slog.New(slog.NewTextHandler(io.Discard, nil)))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/me", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
}

func TestCurrentUserUsesVerifiedAccount(t *testing.T) {
	handler := NewHandlerWithIdentity(slog.New(slog.NewTextHandler(io.Discard, nil)), testVerifier{}, testAccounts{})
	req := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
	req.Header.Set("Authorization", "Bearer valid-test-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"account_id":"account-123"`) {
		t.Fatalf("unexpected response: %d %s", rec.Code, rec.Body.String())
	}
}

func TestUnknownRouteIsNotFound(t *testing.T) {
	handler := NewHandler(slog.New(slog.NewTextHandler(io.Discard, nil)))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/not-found", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}



type testDeviceRepository struct {
	owner      string
	token      string
	credential string
	item       device.Device
	consumed   bool
	revoked    bool
}

func (r *testDeviceRepository) IssueEnrollment(_ context.Context, accountID string, ttl time.Duration) (string, time.Time, error) {
	if accountID != r.owner || ttl <= 0 {
		return "", time.Time{}, device.ErrInvalidInput
	}
	r.token = "single-use-test-token"
	return r.token, time.Now().Add(ttl), nil
}

func (r *testDeviceRepository) Enroll(_ context.Context, token, name string) (device.Device, string, error) {
	if token != r.token || r.consumed {
		return device.Device{}, "", device.ErrInvalidEnrollment
	}
	r.consumed = true
	r.credential = "gateway-test-credential"
	r.item = device.Device{ID: "gateway-1", AccountID: r.owner, Name: name, CreatedAt: time.Now().UTC()}
	return r.item, r.credential, nil
}

func (r *testDeviceRepository) Authenticate(_ context.Context, credential string) (device.Device, error) {
	if credential != r.credential || credential == "" {
		return device.Device{}, device.ErrInvalidCredential
	}
	if r.revoked {
		return device.Device{}, device.ErrDeviceRevoked
	}
	r.item.LastSeenAt = time.Now().UTC()
	return r.item, nil
}

func (r *testDeviceRepository) Get(_ context.Context, accountID, id string) (device.Device, error) {
	if accountID != r.owner || id != r.item.ID {
		return device.Device{}, device.ErrNotFound
	}
	return r.item, nil
}

func (r *testDeviceRepository) List(_ context.Context, accountID string) ([]device.Device, error) {
	if accountID != r.owner || r.item.ID == "" {
		return []device.Device{}, nil
	}
	return []device.Device{r.item}, nil
}

func (r *testDeviceRepository) Revoke(_ context.Context, accountID, id string) error {
	if accountID != r.owner || id != r.item.ID {
		return device.ErrNotFound
	}
	r.revoked = true
	return nil
}

func TestGatewayEnrollmentAndDeviceAuthenticationRoutes(t *testing.T) {
	repo := &testDeviceRepository{owner: "account-123"}
	handler := NewHandlerWithServices(slog.New(slog.NewTextHandler(io.Discard, nil)), testVerifier{}, testAccounts{}, repo)

	issue := httptest.NewRequest(http.MethodPost, "/v1/devices/enrollments", nil)
	issue.Header.Set("Authorization", "Bearer valid-test-token")
	issueRec := httptest.NewRecorder()
	handler.ServeHTTP(issueRec, issue)
	if issueRec.Code != http.StatusCreated {
		t.Fatalf("issue status = %d, body=%s", issueRec.Code, issueRec.Body.String())
	}

	var issued enrollmentResponse
	if err := json.Unmarshal(issueRec.Body.Bytes(), &issued); err != nil {
		t.Fatal(err)
	}
	if issued.Token == "" {
		t.Fatal("enrollment token was not returned")
	}

	consume := httptest.NewRequest(http.MethodPost, "/v1/device-enrollments/consume",
		strings.NewReader(`{"token":"`+issued.Token+`","name":"Test gateway"}`))
	consumeRec := httptest.NewRecorder()
	handler.ServeHTTP(consumeRec, consume)
	if consumeRec.Code != http.StatusCreated {
		t.Fatalf("consume status = %d, body=%s", consumeRec.Code, consumeRec.Body.String())
	}
	if consumeRec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", consumeRec.Header().Get("Cache-Control"))
	}

	var enrolled enrolledDeviceResponse
	if err := json.Unmarshal(consumeRec.Body.Bytes(), &enrolled); err != nil {
		t.Fatal(err)
	}
	if enrolled.Credential == "" || enrolled.ID != "gateway-1" {
		t.Fatalf("unexpected enrollment response: %+v", enrolled)
	}

	heartbeat := httptest.NewRequest(http.MethodPost, "/v1/device/heartbeat", nil)
	heartbeat.Header.Set("Authorization", "Bearer "+enrolled.Credential)
	heartbeatRec := httptest.NewRecorder()
	handler.ServeHTTP(heartbeatRec, heartbeat)
	if heartbeatRec.Code != http.StatusOK {
		t.Fatalf("heartbeat status = %d, body=%s", heartbeatRec.Code, heartbeatRec.Body.String())
	}

	list := httptest.NewRequest(http.MethodGet, "/v1/devices", nil)
	list.Header.Set("Authorization", "Bearer valid-test-token")
	listRec := httptest.NewRecorder()
	handler.ServeHTTP(listRec, list)
	if listRec.Code != http.StatusOK || !strings.Contains(listRec.Body.String(), "gateway-1") {
		t.Fatalf("list response = %d %s", listRec.Code, listRec.Body.String())
	}

	revoke := httptest.NewRequest(http.MethodDelete, "/v1/devices/gateway-1", nil)
	revoke.Header.Set("Authorization", "Bearer valid-test-token")
	revokeRec := httptest.NewRecorder()
	handler.ServeHTTP(revokeRec, revoke)
	if revokeRec.Code != http.StatusNoContent {
		t.Fatalf("revoke status = %d, body=%s", revokeRec.Code, revokeRec.Body.String())
	}

	afterRevoke := httptest.NewRequest(http.MethodPost, "/v1/device/heartbeat", nil)
	afterRevoke.Header.Set("Authorization", "Bearer "+enrolled.Credential)
	afterRevokeRec := httptest.NewRecorder()
	handler.ServeHTTP(afterRevokeRec, afterRevoke)
	if afterRevokeRec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked heartbeat status = %d, want %d", afterRevokeRec.Code, http.StatusUnauthorized)
	}
}

func TestDeviceManagementRoutesRequireUserAuthentication(t *testing.T) {
	repo := &testDeviceRepository{owner: "account-123"}
	handler := NewHandlerWithServices(slog.New(slog.NewTextHandler(io.Discard, nil)), testVerifier{}, testAccounts{}, repo)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/devices", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}
