-- Owner-authorized, per-gateway capability sharing.
-- A grantee receives only the capabilities explicitly granted by the owner.

CREATE UNIQUE INDEX devices_account_id_id_key ON devices (account_id, id);

CREATE TABLE device_sharing_grants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_account_id UUID NOT NULL,
    device_id UUID NOT NULL,
    grantee_account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    capability TEXT NOT NULL CHECK (capability IN ('sms', 'voice', 'data')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    revoked_at TIMESTAMPTZ,
    CHECK (owner_account_id <> grantee_account_id),
    FOREIGN KEY (owner_account_id, device_id)
        REFERENCES devices (account_id, id) ON DELETE CASCADE
);

CREATE INDEX device_sharing_grants_grantee_lookup_idx
    ON device_sharing_grants (grantee_account_id, device_id, capability)
    WHERE revoked_at IS NULL;

CREATE INDEX device_sharing_grants_owner_device_idx
    ON device_sharing_grants (owner_account_id, device_id, created_at DESC);

CREATE UNIQUE INDEX device_sharing_grants_one_active_capability_idx
    ON device_sharing_grants (owner_account_id, device_id, grantee_account_id, capability)
    WHERE revoked_at IS NULL;
