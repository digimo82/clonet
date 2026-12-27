DROP INDEX IF EXISTS devices_presence_state_idx;
ALTER TABLE devices
    DROP CONSTRAINT IF EXISTS devices_reported_capabilities_shape,
    DROP CONSTRAINT IF EXISTS devices_presence_session_consistency,
    DROP COLUMN IF EXISTS presence_updated_at,
    DROP COLUMN IF EXISTS reported_capabilities,
    DROP COLUMN IF EXISTS presence_expires_at,
    DROP COLUMN IF EXISTS presence_session_id,
    DROP COLUMN IF EXISTS presence_state;
