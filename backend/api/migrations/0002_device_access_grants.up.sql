-- Explicit, owner-controlled access grants for individual gateway capabilities.
CREATE TABLE device_access_grants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    owner_account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    grantee_account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,
    CHECK (owner_account_id <> grantee_account_id),
    CHECK (expires_at IS NULL OR expires_at > created_at)
);

CREATE INDEX device_access_grants_owner_device_idx
    ON device_access_grants (owner_account_id, device_id, created_at DESC);
CREATE INDEX device_access_grants_grantee_idx
    ON device_access_grants (grantee_account_id, device_id)
    WHERE revoked_at IS NULL;
CREATE UNIQUE INDEX device_access_grants_active_pair_idx
    ON device_access_grants (device_id, grantee_account_id)
    WHERE revoked_at IS NULL;

CREATE TABLE device_access_grant_capabilities (
    grant_id UUID NOT NULL REFERENCES device_access_grants(id) ON DELETE CASCADE,
    capability TEXT NOT NULL CHECK (capability IN ('sms', 'voice', 'data')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (grant_id, capability)
);

CREATE INDEX device_access_grant_capabilities_capability_idx
    ON device_access_grant_capabilities (capability, grant_id);
