-- SIM/eSIM line inventory and optional line-scoped sharing.
-- Subscriber identifiers (IMSI/ICCID) are intentionally not stored here.
CREATE TABLE device_lines (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_account_id UUID NOT NULL,
    device_id UUID NOT NULL,
    label TEXT NOT NULL CHECK (char_length(label) BETWEEN 1 AND 80),
    kind TEXT NOT NULL CHECK (kind IN ('physical_sim', 'esim')),
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    disabled_at TIMESTAMPTZ,
    UNIQUE (device_id, id),
    FOREIGN KEY (owner_account_id, device_id)
        REFERENCES devices (account_id, id) ON DELETE CASCADE,
    CHECK ((status = 'active' AND disabled_at IS NULL) OR
           (status = 'disabled' AND disabled_at IS NOT NULL))
);

CREATE INDEX device_lines_owner_device_idx
    ON device_lines (owner_account_id, device_id, created_at);

ALTER TABLE device_sharing_grants
    ADD COLUMN line_id UUID;

ALTER TABLE device_sharing_grants
    ADD CONSTRAINT device_sharing_grants_line_device_fk
    FOREIGN KEY (device_id, line_id)
    REFERENCES device_lines (device_id, id) ON DELETE CASCADE;

CREATE INDEX device_sharing_grants_line_lookup_idx
    ON device_sharing_grants (grantee_account_id, line_id, capability)
    WHERE revoked_at IS NULL AND line_id IS NOT NULL;

-- A line-scoped grant is distinct from a gateway-wide grant.
CREATE UNIQUE INDEX device_sharing_grants_one_active_line_capability_idx
    ON device_sharing_grants (owner_account_id, device_id, line_id, grantee_account_id, capability)
    WHERE revoked_at IS NULL AND line_id IS NOT NULL;
