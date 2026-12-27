package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/digimo82/clonet/backend/api/internal/device"
	"github.com/digimo82/clonet/backend/api/internal/identity"
	"github.com/gorilla/websocket"
)

type testVerifier struct{}

func (testVerifier) Verify(context.Context, string) (identity.ExternalIdentity, error) {
	return identity.ExternalIdentity{Issuer: "https://issuer.example", Subject: "subject-1"}, nil
}

type testAccounts struct{}

func (testAccounts) ResolveAccount(context.Context, string, string) (string, error) {
	return "account-123", nil
}

type testDeviceRepository struct {
	accessible           []device.AccessibleDevice
	owner                string
	item                 device.Device
	grants               []device.SharingGrant
	lines                []device.Line
	token                string
	credential           string
	revoked              bool
	presenceMu           sync.Mutex
	presenceState        device.PresenceState
	presenceSession      string
	reportedCapabilities device.CapabilityReport
}

func (r *testDeviceRepository) IssueEnrollment(_ context.Context, accountID string, ttl time.Duration) (string, time.Time, error) {
	if accountID != r.owner || ttl <= 0 {
		return "", time.Time{}, device.ErrInvalidInput
	}
	r.token = "test-enrollment-token"
	return r.token, time.Now().Add(ttl), nil
}

func (r *testDeviceRepository) Enroll(_ context.Context, token, name string) (device.Device, string, error) {
	if token != r.token || token == "" {
		return device.Device{}, "", device.ErrInvalidEnrollment
	}
	r.credential = "test-gateway-credential"
	r.item = device.Device{ID: "gateway-1", AccountID: r.owner, Name: name, CreatedAt: time.Now().UTC()}
	return r.item, r.credential, nil
}

func (r *testDeviceRepository) Authenticate(_ context.Context, credential string) (device.Device, error) {
	if credential != r.credential || credential == "" || r.revoked {
		return device.Device{}, device.ErrInvalidCredential
	}
	r.item.LastSeenAt = time.Now().UTC()
	return r.item, nil
}

func (r *testDeviceRepository) Get(_ context.Context, accountID, deviceID string) (device.Device, error) {
	if accountID != r.owner || deviceID != r.item.ID {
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

func (r *testDeviceRepository) ListAccessible(_ context.Context, accountID string) ([]device.AccessibleDevice, error) {
	if r.accessible != nil {
		return append([]device.AccessibleDevice(nil), r.accessible...), nil
	}
	if accountID != r.owner || r.item.ID == "" {
		return []device.AccessibleDevice{}, nil
	}
	granted := device.AccessCapabilities{SMS: true, Voice: true, Data: true}
	reported := r.item.ReportedCapabilities
	return []device.AccessibleDevice{{Device: r.item, IsOwner: true, GrantedCapabilities: granted, AvailableCapabilities: device.AccessCapabilities{SMS: reported.SMS, Voice: reported.Voice, Data: reported.Data}, Lines: []device.AccessibleLine{}}}, nil
}

func (r *testDeviceRepository) Revoke(_ context.Context, accountID, deviceID string) error {
	if accountID != r.owner || deviceID != r.item.ID {
		return device.ErrNotFound
	}
	r.revoked = true
	return nil
}

func (r *testDeviceRepository) CreateGrant(_ context.Context, ownerID, deviceID, granteeID string, capability device.Capability) (device.SharingGrant, error) {
	if ownerID != r.owner || deviceID != r.item.ID {
		return device.SharingGrant{}, device.ErrNotFound
	}
	if granteeID == "" || granteeID == ownerID {
		return device.SharingGrant{}, device.ErrInvalidInput
	}
	if !capability.Valid() {
		return device.SharingGrant{}, device.ErrInvalidCapability
	}
	for _, existing := range r.grants {
		if existing.GranteeAccountID == granteeID && existing.Capability == capability && existing.RevokedAt == nil {
			return device.SharingGrant{}, device.ErrGrantExists
		}
	}
	grant := device.SharingGrant{
		ID: "grant-1", DeviceID: deviceID, OwnerAccountID: ownerID,
		GranteeAccountID: granteeID, Capability: capability, CreatedAt: time.Now().UTC(),
	}
	r.grants = append(r.grants, grant)
	return grant, nil
}

func (r *testDeviceRepository) ListGrants(_ context.Context, ownerID, deviceID string) ([]device.SharingGrant, error) {
	if ownerID != r.owner || deviceID != r.item.ID {
		return nil, device.ErrNotFound
	}
	return append([]device.SharingGrant(nil), r.grants...), nil
}

func (r *testDeviceRepository) RevokeGrant(_ context.Context, ownerID, grantID string) error {
	if ownerID != r.owner {
		return device.ErrGrantNotFound
	}
	for i := range r.grants {
		if r.grants[i].ID == grantID {
			now := time.Now().UTC()
			r.grants[i].RevokedAt = &now
			return nil
		}
	}
	return device.ErrGrantNotFound
}

func (r *testDeviceRepository) CreateLine(_ context.Context, ownerID, deviceID, label string, kind device.LineKind) (device.Line, error) {
	if ownerID != r.owner || deviceID != r.item.ID {
		return device.Line{}, device.ErrNotFound
	}
	if strings.TrimSpace(label) == "" || len(label) > 80 || !kind.Valid() {
		return device.Line{}, device.ErrInvalidInput
	}
	line := device.Line{ID: "line-1", DeviceID: deviceID, OwnerAccountID: ownerID, Label: label, Kind: kind, Status: device.LineStatusActive, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	r.lines = append(r.lines, line)
	return line, nil
}

func (r *testDeviceRepository) ListLines(_ context.Context, ownerID, deviceID string) ([]device.Line, error) {
	if ownerID != r.owner || deviceID != r.item.ID {
		return nil, device.ErrNotFound
	}
	return append([]device.Line(nil), r.lines...), nil
}

func (r *testDeviceRepository) SetLineStatus(_ context.Context, ownerID, deviceID, lineID string, status device.LineStatus) (device.Line, error) {
	if !status.Valid() {
		return device.Line{}, device.ErrInvalidInput
	}
	if ownerID != r.owner || deviceID != r.item.ID {
		return device.Line{}, device.ErrLineNotFound
	}
	for i := range r.lines {
		if r.lines[i].ID == lineID {
			r.lines[i].Status = status
			r.lines[i].UpdatedAt = time.Now().UTC()
			if status == device.LineStatusDisabled {
				now := time.Now().UTC()
				r.lines[i].DisabledAt = &now
			} else {
				r.lines[i].DisabledAt = nil
			}
			return r.lines[i], nil
		}
	}
	return device.Line{}, device.ErrLineNotFound
}

func (r *testDeviceRepository) CreateLineGrant(_ context.Context, ownerID, deviceID, lineID, granteeID string, capability device.Capability) (device.SharingGrant, error) {
	if ownerID != r.owner || deviceID != r.item.ID {
		return device.SharingGrant{}, device.ErrNotFound
	}
	if granteeID == "" || granteeID == ownerID {
		return device.SharingGrant{}, device.ErrInvalidInput
	}
	if !capability.Valid() {
		return device.SharingGrant{}, device.ErrInvalidCapability
	}
	var lineFound bool
	for _, line := range r.lines {
		if line.ID == lineID && line.Status == device.LineStatusActive {
			lineFound = true
		}
	}
	if !lineFound {
		return device.SharingGrant{}, device.ErrLineNotFound
	}
	for _, existing := range r.grants {
		if existing.LineID != nil && *existing.LineID == lineID && existing.GranteeAccountID == granteeID && existing.Capability == capability && existing.RevokedAt == nil {
			return device.SharingGrant{}, device.ErrGrantExists
		}
	}
	id := lineID
	grant := device.SharingGrant{ID: "line-grant-1", DeviceID: deviceID, OwnerAccountID: ownerID, GranteeAccountID: granteeID, Capability: capability, LineID: &id, CreatedAt: time.Now().UTC()}
	r.grants = append(r.grants, grant)
	return grant, nil
}

func (r *testDeviceRepository) ListLineGrants(_ context.Context, ownerID, deviceID, lineID string) ([]device.SharingGrant, error) {
	if ownerID != r.owner || deviceID != r.item.ID {
		return nil, device.ErrNotFound
	}
	result := make([]device.SharingGrant, 0)
	for _, grant := range r.grants {
		if grant.LineID != nil && *grant.LineID == lineID {
			result = append(result, grant)
		}
	}
	return result, nil
}

func (r *testDeviceRepository) MarkOnline(_ context.Context, deviceID, sessionID string) error {
	r.presenceMu.Lock()
	defer r.presenceMu.Unlock()
	if r.revoked || deviceID != r.item.ID {
		return device.ErrDeviceRevoked
	}
	r.presenceState = device.PresenceOnline
	r.presenceSession = sessionID
	r.reportedCapabilities = device.CapabilityReport{}
	return nil
}

func (r *testDeviceRepository) MarkOffline(_ context.Context, deviceID, sessionID string) error {
	r.presenceMu.Lock()
	defer r.presenceMu.Unlock()
	if deviceID == r.item.ID && r.presenceSession == sessionID {
		r.presenceState = device.PresenceOffline
		r.presenceSession = ""
	}
	return nil
}

func (r *testDeviceRepository) UpdateCapabilities(_ context.Context, deviceID, sessionID string, report device.CapabilityReport) error {
	r.presenceMu.Lock()
	defer r.presenceMu.Unlock()
	if deviceID != r.item.ID || r.presenceState != device.PresenceOnline || r.presenceSession != sessionID || r.revoked {
		return device.ErrPresenceSessionLost
	}
	r.reportedCapabilities = report
	return nil
}

func (r *testDeviceRepository) TouchPresence(_ context.Context, deviceID, sessionID string) error {
	r.presenceMu.Lock()
	defer r.presenceMu.Unlock()
	if deviceID != r.item.ID || r.presenceState != device.PresenceOnline || r.presenceSession != sessionID || r.revoked {
		return device.ErrPresenceSessionLost
	}
	return nil
}

func (r *testDeviceRepository) presenceSnapshot() (device.PresenceState, string, device.CapabilityReport) {
	r.presenceMu.Lock()
	defer r.presenceMu.Unlock()
	return r.presenceState, r.presenceSession, r.reportedCapabilities
}

func TestAuthenticatedGatewayWebSocketPresenceAndCapabilities(t *testing.T) {
	repo := &testDeviceRepository{
		owner:      "account-123",
		item:       device.Device{ID: "gateway-1", AccountID: "account-123", Name: "Gateway"},
		credential: "device-secret",
	}
	handler := NewHandlerWithServices(slog.New(slog.NewTextHandler(io.Discard, nil)), testVerifier{}, testAccounts{}, repo)
	server := httptest.NewServer(handler)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/v1/device/ws"
	headers := http.Header{"Authorization": []string{"Bearer device-secret"}}
	conn, response, err := websocket.DefaultDialer.Dial(wsURL, headers)
	if err != nil {
		if response != nil {
			t.Fatalf("websocket dial failed: %v (HTTP %d)", err, response.StatusCode)
		}
		t.Fatalf("websocket dial failed: %v", err)
	}
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))

	report := device.CapabilityReport{SMS: true, Voice: false, Data: true}
	if err := conn.WriteJSON(gatewayMessage{Type: "capabilities", Capabilities: &report}); err != nil {
		t.Fatal(err)
	}
	var ack gatewayAcknowledgement
	if err := conn.ReadJSON(&ack); err != nil {
		t.Fatal(err)
	}
	if ack.Type != "ack" || ack.RequestType != "capabilities" {
		t.Fatalf("unexpected capabilities acknowledgement: %+v", ack)
	}
	state, _, reported := repo.presenceSnapshot()
	if state != device.PresenceOnline || reported != report {
		t.Fatalf("presence/report = (%s, %+v), want online and %+v", state, reported, report)
	}

	if err := conn.WriteJSON(gatewayMessage{Type: "heartbeat"}); err != nil {
		t.Fatal(err)
	}
	if err := conn.ReadJSON(&ack); err != nil {
		t.Fatal(err)
	}
	if ack.RequestType != "heartbeat" {
		t.Fatalf("heartbeat acknowledgement = %+v", ack)
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	state, session, _ := repo.presenceSnapshot()
	for state != device.PresenceOffline && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		state, session, _ = repo.presenceSnapshot()
	}
	if state != device.PresenceOffline || session != "" {
		t.Fatalf("disconnected gateway presence = (%s, %q), want offline", state, session)
	}
}

func TestGatewayWebSocketRequiresDeviceCredential(t *testing.T) {
	repo := &testDeviceRepository{
		owner:      "account-123",
		item:       device.Device{ID: "gateway-1", AccountID: "account-123", Name: "Gateway"},
		credential: "device-secret",
	}
	handler := NewHandlerWithServices(slog.New(slog.NewTextHandler(io.Discard, nil)), testVerifier{}, testAccounts{}, repo)
	server := httptest.NewServer(handler)
	defer server.Close()
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/v1/device/ws"
	conn, response, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if conn != nil {
		_ = conn.Close()
	}
	if err == nil || response == nil || response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated websocket response = (%v, %v), want HTTP 401", response, err)
	}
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

func TestOwnerCanCreateListAndRevokeCapabilityGrant(t *testing.T) {
	repo := &testDeviceRepository{
		owner: "account-123",
		item:  device.Device{ID: "gateway-1", AccountID: "account-123", Name: "Gateway"},
	}
	handler := NewHandlerWithServices(slog.New(slog.NewTextHandler(io.Discard, nil)), testVerifier{}, testAccounts{}, repo)

	create := httptest.NewRequest(http.MethodPost, "/v1/devices/gateway-1/grants",
		strings.NewReader(`{"grantee_account_id":"account-456","capability":"sms"}`))
	create.Header.Set("Authorization", "Bearer valid-test-token")
	createRec := httptest.NewRecorder()
	handler.ServeHTTP(createRec, create)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create grant status = %d, body=%s", createRec.Code, createRec.Body.String())
	}
	var grant device.SharingGrant
	if err := json.Unmarshal(createRec.Body.Bytes(), &grant); err != nil {
		t.Fatal(err)
	}
	if grant.Capability != device.CapabilitySMS || grant.GranteeAccountID != "account-456" {
		t.Fatalf("unexpected grant response: %+v", grant)
	}

	list := httptest.NewRequest(http.MethodGet, "/v1/devices/gateway-1/grants", nil)
	list.Header.Set("Authorization", "Bearer valid-test-token")
	listRec := httptest.NewRecorder()
	handler.ServeHTTP(listRec, list)
	if listRec.Code != http.StatusOK || !strings.Contains(listRec.Body.String(), "grant-1") {
		t.Fatalf("list grants response = %d %s", listRec.Code, listRec.Body.String())
	}

	revoke := httptest.NewRequest(http.MethodDelete, "/v1/device-grants/grant-1", nil)
	revoke.Header.Set("Authorization", "Bearer valid-test-token")
	revokeRec := httptest.NewRecorder()
	handler.ServeHTTP(revokeRec, revoke)
	if revokeRec.Code != http.StatusNoContent {
		t.Fatalf("revoke grant status = %d, body=%s", revokeRec.Code, revokeRec.Body.String())
	}
	if repo.grants[0].RevokedAt == nil {
		t.Fatal("grant was not marked revoked")
	}
}

func TestOwnerCanManageLineInventory(t *testing.T) {
	repo := &testDeviceRepository{
		owner: "account-123",
		item:  device.Device{ID: "gateway-1", AccountID: "account-123", Name: "Gateway"},
	}
	handler := NewHandlerWithServices(slog.New(slog.NewTextHandler(io.Discard, nil)), testVerifier{}, testAccounts{}, repo)

	create := httptest.NewRequest(http.MethodPost, "/v1/devices/gateway-1/lines", strings.NewReader(`{"label":"Primary SIM","kind":"physical_sim"}`))
	create.Header.Set("Authorization", "Bearer valid-test-token")
	createRec := httptest.NewRecorder()
	handler.ServeHTTP(createRec, create)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create line status = %d, body=%s", createRec.Code, createRec.Body.String())
	}
	var line device.Line
	if err := json.Unmarshal(createRec.Body.Bytes(), &line); err != nil {
		t.Fatal(err)
	}
	if line.ID != "line-1" || line.Status != device.LineStatusActive || line.Kind != device.LineKindPhysicalSIM {
		t.Fatalf("unexpected line response: %+v", line)
	}

	list := httptest.NewRequest(http.MethodGet, "/v1/devices/gateway-1/lines", nil)
	list.Header.Set("Authorization", "Bearer valid-test-token")
	listRec := httptest.NewRecorder()
	handler.ServeHTTP(listRec, list)
	if listRec.Code != http.StatusOK || !strings.Contains(listRec.Body.String(), "Primary SIM") {
		t.Fatalf("list lines response = %d %s", listRec.Code, listRec.Body.String())
	}

	update := httptest.NewRequest(http.MethodPatch, "/v1/devices/gateway-1/lines/line-1", strings.NewReader(`{"status":"disabled"}`))
	update.Header.Set("Authorization", "Bearer valid-test-token")
	updateRec := httptest.NewRecorder()
	handler.ServeHTTP(updateRec, update)
	if updateRec.Code != http.StatusOK {
		t.Fatalf("disable line status = %d, body=%s", updateRec.Code, updateRec.Body.String())
	}
	if repo.lines[0].Status != device.LineStatusDisabled || repo.lines[0].DisabledAt == nil {
		t.Fatalf("line was not disabled: %+v", repo.lines[0])
	}
}

func TestOwnerCanManageLineScopedCapabilityGrants(t *testing.T) {
	repo := &testDeviceRepository{
		owner: "account-123",
		item:  device.Device{ID: "gateway-1", AccountID: "account-123", Name: "Gateway"},
		lines: []device.Line{{ID: "line-1", DeviceID: "gateway-1", OwnerAccountID: "account-123", Label: "Primary SIM", Kind: device.LineKindPhysicalSIM, Status: device.LineStatusActive}},
	}
	handler := NewHandlerWithServices(slog.New(slog.NewTextHandler(io.Discard, nil)), testVerifier{}, testAccounts{}, repo)

	create := httptest.NewRequest(http.MethodPost, "/v1/devices/gateway-1/lines/line-1/grants", strings.NewReader(`{"grantee_account_id":"account-456","capability":"sms"}`))
	create.Header.Set("Authorization", "Bearer valid-test-token")
	createRec := httptest.NewRecorder()
	handler.ServeHTTP(createRec, create)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create line grant status = %d, body=%s", createRec.Code, createRec.Body.String())
	}
	var grant device.SharingGrant
	if err := json.Unmarshal(createRec.Body.Bytes(), &grant); err != nil {
		t.Fatal(err)
	}
	if grant.LineID == nil || *grant.LineID != "line-1" || grant.Capability != device.CapabilitySMS {
		t.Fatalf("unexpected line grant: %+v", grant)
	}

	list := httptest.NewRequest(http.MethodGet, "/v1/devices/gateway-1/lines/line-1/grants", nil)
	list.Header.Set("Authorization", "Bearer valid-test-token")
	listRec := httptest.NewRecorder()
	handler.ServeHTTP(listRec, list)
	if listRec.Code != http.StatusOK || !strings.Contains(listRec.Body.String(), "line-grant-1") {
		t.Fatalf("list line grants response = %d %s", listRec.Code, listRec.Body.String())
	}

	revoke := httptest.NewRequest(http.MethodDelete, "/v1/device-grants/line-grant-1", nil)
	revoke.Header.Set("Authorization", "Bearer valid-test-token")
	revokeRec := httptest.NewRecorder()
	handler.ServeHTTP(revokeRec, revoke)
	if revokeRec.Code != http.StatusNoContent || repo.grants[0].RevokedAt == nil {
		t.Fatalf("revoke line grant response = %d %s", revokeRec.Code, revokeRec.Body.String())
	}
}

func TestLineInventoryRoutesRequireOwnerAuthentication(t *testing.T) {
	repo := &testDeviceRepository{owner: "account-123"}
	handler := NewHandlerWithServices(slog.New(slog.NewTextHandler(io.Discard, nil)), testVerifier{}, testAccounts{}, repo)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/devices/gateway-1/lines", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestSharingGrantRoutesRequireOwnerAuthentication(t *testing.T) {
	repo := &testDeviceRepository{owner: "account-123"}
	handler := NewHandlerWithServices(slog.New(slog.NewTextHandler(io.Discard, nil)), testVerifier{}, testAccounts{}, repo)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/devices/gateway-1/grants", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestOwnerCanIssueAndConsumeGatewayEnrollment(t *testing.T) {
	repo := &testDeviceRepository{owner: "account-123"}
	handler := NewHandlerWithServices(slog.New(slog.NewTextHandler(io.Discard, nil)), testVerifier{}, testAccounts{}, repo)

	issue := httptest.NewRequest(http.MethodPost, "/v1/devices/enrollments", strings.NewReader(`{"ttl_seconds":300}`))
	issue.Header.Set("Authorization", "Bearer valid-test-token")
	issueRec := httptest.NewRecorder()
	handler.ServeHTTP(issueRec, issue)
	if issueRec.Code != http.StatusCreated {
		t.Fatalf("issue enrollment status = %d, body=%s", issueRec.Code, issueRec.Body.String())
	}
	if got := issueRec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("issue enrollment Cache-Control = %q, want no-store", got)
	}
	var issued enrollmentResponse
	if err := json.Unmarshal(issueRec.Body.Bytes(), &issued); err != nil {
		t.Fatal(err)
	}
	if issued.Token == "" || issued.ExpiresAt.IsZero() {
		t.Fatalf("incomplete enrollment response: %+v", issued)
	}

	consume := httptest.NewRequest(http.MethodPost, "/v1/device-enrollments/consume",
		strings.NewReader(`{"token":"`+issued.Token+`","name":"Living room gateway"}`))
	consumeRec := httptest.NewRecorder()
	handler.ServeHTTP(consumeRec, consume)
	if consumeRec.Code != http.StatusCreated {
		t.Fatalf("consume enrollment status = %d, body=%s", consumeRec.Code, consumeRec.Body.String())
	}
	if got := consumeRec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("consume enrollment Cache-Control = %q, want no-store", got)
	}
	var enrolled enrolledDeviceResponse
	if err := json.Unmarshal(consumeRec.Body.Bytes(), &enrolled); err != nil {
		t.Fatal(err)
	}
	if enrolled.ID != "gateway-1" || enrolled.Name != "Living room gateway" || enrolled.Credential == "" {
		t.Fatalf("incomplete enrolled device response: %+v", enrolled)
	}
}

func TestGatewayEnrollmentIssuanceRequiresOwnerAuthentication(t *testing.T) {
	repo := &testDeviceRepository{owner: "account-123"}
	handler := NewHandlerWithServices(slog.New(slog.NewTextHandler(io.Discard, nil)), testVerifier{}, testAccounts{}, repo)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/devices/enrollments", strings.NewReader(`{}`)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if repo.token != "" {
		t.Fatal("unauthenticated request issued an enrollment token")
	}
}

func TestGatewayEnrollmentRejectsInvalidLifetimeAndUnknownFields(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "invalid lifetime", body: `{"ttl_seconds":-1}`},
		{name: "unknown field", body: `{"ttl_seconds":300,"account_id":"attacker"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &testDeviceRepository{owner: "account-123"}
			handler := NewHandlerWithServices(slog.New(slog.NewTextHandler(io.Discard, nil)), testVerifier{}, testAccounts{}, repo)
			req := httptest.NewRequest(http.MethodPost, "/v1/devices/enrollments", strings.NewReader(tt.body))
			req.Header.Set("Authorization", "Bearer valid-test-token")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusBadRequest, rec.Body.String())
			}
			if repo.token != "" {
				t.Fatal("invalid request issued an enrollment token")
			}
		})
	}
}

func TestAccessibleGatewayListing(t *testing.T) {
	repo := &testDeviceRepository{owner: "account-123", item: device.Device{ID: "gateway-1", AccountID: "account-123", Name: "Gateway", ReportedCapabilities: device.CapabilityReport{SMS: true, Data: true}}}
	handler := NewHandlerWithServices(slog.New(slog.NewTextHandler(io.Discard, nil)), testVerifier{}, testAccounts{}, repo)
	unauth := httptest.NewRecorder()
	handler.ServeHTTP(unauth, httptest.NewRequest(http.MethodGet, "/v1/access/devices", nil))
	if unauth.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status=%d", unauth.Code)
	}
	req := httptest.NewRequest(http.MethodGet, "/v1/access/devices", nil)
	req.Header.Set("Authorization", "Bearer valid-test-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("expected no-store response")
	}
	for _, part := range []string{`"is_owner":true`, `"granted_capabilities":{"sms":true,"voice":true,"data":true}`, `"available_capabilities":{"sms":true,"voice":false,"data":true}`} {
		if !strings.Contains(rec.Body.String(), part) {
			t.Fatalf("missing %s in %s", part, rec.Body.String())
		}
	}
}
