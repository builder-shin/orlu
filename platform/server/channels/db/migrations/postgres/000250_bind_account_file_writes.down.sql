DO $$ BEGIN
    IF EXISTS (SELECT FROM AccountLegacyUploadPaths) OR EXISTS (SELECT FROM FileInfo WHERE ImportUploadId IS NOT NULL) OR EXISTS (SELECT FROM AccountFileWrites WHERE Purpose <> 'original' OR ChannelId <> '' OR ActorId <> '' OR SourceFileId <> '')
        OR EXISTS (SELECT FROM Users WHERE ProfileWriteId IS NOT NULL)
        OR EXISTS (SELECT FROM FileInfo WHERE PayloadOwnerId IS NOT NULL)
    THEN RAISE EXCEPTION 'managed file references exist'; END IF;
END $$;
ALTER TABLE Users DROP COLUMN ProfileWriteId;
ALTER TABLE FileInfo DROP COLUMN PayloadOwnerId;
ALTER TABLE AccountFileWrites DROP COLUMN SourceOwnerId, DROP COLUMN SourceFileId,
    DROP COLUMN ChannelId, DROP COLUMN ActorId, DROP COLUMN Purpose;
ALTER TABLE AccountFileWrites DROP CONSTRAINT accountfilewrites_state_check,
    ADD CONSTRAINT accountfilewrites_state_check CHECK (State IN ('reserved','uploading','sealed','stored','aborting','discarding'));
DROP TABLE AccountLegacyUploadPaths;
ALTER TABLE FileInfo DROP COLUMN ImportUploadId;
ALTER TABLE AccountFileWrites DROP COLUMN ReportPart;
