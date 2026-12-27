DROP INDEX IF EXISTS device_sharing_grants_one_active_line_capability_idx;
DROP INDEX IF EXISTS device_sharing_grants_line_lookup_idx;
ALTER TABLE device_sharing_grants DROP CONSTRAINT IF EXISTS device_sharing_grants_line_device_fk;
ALTER TABLE device_sharing_grants DROP COLUMN IF EXISTS line_id;
DROP INDEX IF EXISTS device_lines_owner_device_idx;
DROP TABLE IF EXISTS device_lines;
