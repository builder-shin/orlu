DO $$
BEGIN
    -- Keep in-flight S3 recovery records through a downgrade.
    LOCK TABLE AccountFileWrites IN ACCESS EXCLUSIVE MODE;
    IF EXISTS (SELECT FROM AccountFileWrites) THEN
        RAISE EXCEPTION 'Cannot remove AccountFileWrites while file writes require recovery';
    END IF;
    DROP TABLE AccountFileWrites;
END $$;
