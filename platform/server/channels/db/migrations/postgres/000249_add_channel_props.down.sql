DO $$
BEGIN
    LOCK TABLE channels IN ACCESS EXCLUSIVE MODE;
    IF EXISTS (SELECT FROM channels WHERE props @> '{"account_deletion_read_only":true}'::jsonb) THEN
        RAISE EXCEPTION 'Cannot drop channel properties while account deletion channels are read-only';
    END IF;
    ALTER TABLE channels DROP COLUMN props;
END $$;
