ALTER TABLE devices
    ADD COLUMN presence_state TEXT NOT NULL DEFAULT 'offline'
        CHECK (presence_state IN ('offline', 'online')),
    ADD COLUMN presence_session_id UUID,
    ADD COLUMN presence_expires_at TIMESTAMPTZ,
    ADD COLUMN reported_capabilities JSONB NOT NULL
        DEFAULT '{"sms":false,"voice":false,"data":false}'::jsonb,
    ADD COLUMN presence_updated_at TIMESTAMPTZ,
    ADD CONSTRAINT devices_presence_session_consistency CHECK (
        (presence_state = 'online' AND presence_session_id IS NOT NULL AND presence_expires_at IS NOT NULL) OR
        (presence_state = 'offline' AND presence_session_id IS NULL AND presence_expires_at IS NULL)
    ),
    ADD CONSTRAINT devices_reported_capabilities_shape CHECK (
        jsonb_typeof(reported_capabilities) = 'object'
        AND reported_capabilities ? 'sms'
        AND jsonb_typeof(reported_capabilities->'sms') = 'boolean'
        AND reported_capabilities ? 'voice'
        AND jsonb_typeof(reported_capabilities->'voice') = 'boolean'
        AND reported_capabilities ? 'data'
        AND jsonb_typeof(reported_capabilities->'data') = 'boolean'
        AND (reported_capabilities - 'sms' - 'voice' - 'data') = '{}'::jsonb
    );
CREATE INDEX devices_presence_state_idx ON devices (presence_state, presence_expires_at);
