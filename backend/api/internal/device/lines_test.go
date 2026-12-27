package device

import (
	"context"
	"errors"
	"testing"
)

func TestPostgresLineScopedGrantIsolation(t *testing.T) {
	repo, pool, _ := integrationRepository(t)
	ctx := context.Background()
	owner := createTestAccount(t, pool)
	grantee := createTestAccount(t, pool)
	outsider := createTestAccount(t, pool)
	token, _, err := repo.IssueEnrollment(ctx, owner, DefaultEnrollmentTTL)
	if err != nil {
		t.Fatal(err)
	}
	gateway, _, err := repo.Enroll(ctx, token, "Line scoped grants")
	if err != nil {
		t.Fatal(err)
	}
	lineA, err := repo.CreateLine(ctx, owner, gateway.ID, "Line A", LineKindPhysicalSIM)
	if err != nil {
		t.Fatal(err)
	}
	lineB, err := repo.CreateLine(ctx, owner, gateway.ID, "Line B", LineKindESIM)
	if err != nil {
		t.Fatal(err)
	}
	grant, err := repo.CreateLineGrant(ctx, owner, gateway.ID, lineB.ID, grantee, CapabilitySMS)
	if err != nil {
		t.Fatal(err)
	}
	if grant.LineID == nil || *grant.LineID != lineB.ID {
		t.Fatalf("grant line_id = %v, want %s", grant.LineID, lineB.ID)
	}
	if allowed, err := repo.HasCapability(ctx, grantee, gateway.ID, CapabilitySMS); err != nil || allowed {
		t.Fatalf("line-scoped grant leaked to gateway-wide capability: (%v, %v)", allowed, err)
	}
	if allowed, err := repo.HasLineCapability(ctx, grantee, gateway.ID, lineB.ID, CapabilitySMS); err != nil || !allowed {
		t.Fatalf("granted line access = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := repo.HasLineCapability(ctx, grantee, gateway.ID, lineA.ID, CapabilitySMS); err != nil || allowed {
		t.Fatalf("unshared line access = (%v, %v), want (false, nil)", allowed, err)
	}
	if _, err := repo.CreateLineGrant(ctx, outsider, gateway.ID, lineB.ID, grantee, CapabilitySMS); !errors.Is(err, ErrLineNotFound) {
		t.Fatalf("cross-owner line grant error = %v, want ErrLineNotFound", err)
	}
	if _, err := repo.CreateLineGrant(ctx, owner, gateway.ID, lineB.ID, grantee, CapabilitySMS); !errors.Is(err, ErrGrantExists) {
		t.Fatalf("duplicate line grant error = %v, want ErrGrantExists", err)
	}
	grants, err := repo.ListLineGrants(ctx, owner, gateway.ID, lineB.ID)
	if err != nil || len(grants) != 1 || grants[0].ID != grant.ID {
		t.Fatalf("list line grants = (%+v, %v), want grant %s", grants, err, grant.ID)
	}
	if err := repo.RevokeGrant(ctx, owner, grant.ID); err != nil {
		t.Fatal(err)
	}
	if allowed, err := repo.HasLineCapability(ctx, grantee, gateway.ID, lineB.ID, CapabilitySMS); err != nil || allowed {
		t.Fatalf("revoked line grant access = (%v, %v), want (false, nil)", allowed, err)
	}
	voiceGrant, err := repo.CreateLineGrant(ctx, owner, gateway.ID, lineB.ID, grantee, CapabilityVoice)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetLineStatus(ctx, owner, gateway.ID, lineB.ID, LineStatusDisabled); err != nil {
		t.Fatal(err)
	}
	if allowed, err := repo.HasLineCapability(ctx, grantee, gateway.ID, lineB.ID, CapabilityVoice); err != nil || allowed {
		t.Fatalf("disabled line access = (%v, %v), want (false, nil); grant=%s", allowed, err, voiceGrant.ID)
	}
}

func TestPostgresLineInventoryAndCapabilityLifecycle(t *testing.T) {
	repo, pool, _ := integrationRepository(t)

	ctx := context.Background()
	owner := createTestAccount(t, pool)
	grantee := createTestAccount(t, pool)
	outsider := createTestAccount(t, pool)
	token, _, err := repo.IssueEnrollment(ctx, owner, DefaultEnrollmentTTL)
	if err != nil {
		t.Fatal(err)
	}
	gateway, _, err := repo.Enroll(ctx, token, "Line inventory gateway")
	if err != nil {
		t.Fatal(err)
	}

	line, err := repo.CreateLine(ctx, owner, gateway.ID, "Primary SIM", LineKindPhysicalSIM)
	if err != nil {
		t.Fatal(err)
	}
	if line.ID == "" || line.DeviceID != gateway.ID || line.Status != LineStatusActive {
		t.Fatalf("unexpected line: %+v", line)
	}
	lines, err := repo.ListLines(ctx, owner, gateway.ID)
	if err != nil || len(lines) != 1 || lines[0].ID != line.ID {
		t.Fatalf("list lines = (%+v, %v), want one line", lines, err)
	}
	if _, err := repo.CreateLine(ctx, outsider, gateway.ID, "Unauthorized", LineKindESIM); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-owner line creation error = %v, want ErrNotFound", err)
	}

	if _, err := repo.CreateGrant(ctx, owner, gateway.ID, grantee, CapabilitySMS); err != nil {
		t.Fatal(err)
	}
	allowed, err := repo.HasLineCapability(ctx, grantee, gateway.ID, line.ID, CapabilitySMS)
	if err != nil || !allowed {
		t.Fatalf("gateway grant should authorize active line: (%v, %v)", allowed, err)
	}
	if allowed, err := repo.HasLineCapability(ctx, outsider, gateway.ID, line.ID, CapabilitySMS); err != nil || allowed {
		t.Fatalf("outsider line access = (%v, %v), want false", allowed, err)
	}

	disabled, err := repo.SetLineStatus(ctx, owner, gateway.ID, line.ID, LineStatusDisabled)
	if err != nil {
		t.Fatal(err)
	}
	if disabled.DisabledAt == nil || disabled.Status != LineStatusDisabled {
		t.Fatalf("disabled line metadata missing: %+v", disabled)
	}
	if allowed, err := repo.HasLineCapability(ctx, grantee, gateway.ID, line.ID, CapabilitySMS); err != nil || allowed {
		t.Fatalf("disabled line remained authorized: (%v, %v)", allowed, err)
	}
	if _, err := repo.SetLineStatus(ctx, outsider, gateway.ID, line.ID, LineStatusActive); !errors.Is(err, ErrLineNotFound) {
		t.Fatalf("cross-owner line update error = %v, want ErrLineNotFound", err)
	}
}
