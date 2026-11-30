-- Only server-owned operations write persistent channel properties.
ALTER TABLE channels ADD COLUMN IF NOT EXISTS props jsonb;
