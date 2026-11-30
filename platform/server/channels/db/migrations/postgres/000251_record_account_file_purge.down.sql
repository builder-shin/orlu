DO $$ BEGIN
    IF EXISTS (SELECT FROM AccountLegacyUploadPaths WHERE ExpectedSize IS NOT NULL OR StoragePrefix IS NOT NULL OR ScopeId<>'' OR DeleteDecided OR DetachedRefs <> '[]'::jsonb) OR EXISTS (SELECT FROM AccountFileWrites WHERE RepairJobId IS NOT NULL OR PreviouslyLinked) OR EXISTS (SELECT FROM AccountDeletionFileItems) OR EXISTS (SELECT FROM FileInfo WHERE StorageId IS NOT NULL) THEN
        RAISE EXCEPTION 'account file storage bindings exist';
    END IF;
END $$;
DROP TABLE AccountDeletionFileItems;
ALTER TABLE FileInfo DROP COLUMN StorageId;
ALTER TABLE AccountFileWrites DROP COLUMN RepairJobId, DROP COLUMN RepairKey, DROP COLUMN RepairPostId;
DROP INDEX idx_fileinfo_noncanonical_paths;
DROP INDEX idx_fileinfo_physical_thumbnail;
DROP INDEX idx_fileinfo_physical_preview;
DROP INDEX idx_fileinfo_physical_path;
DROP FUNCTION account_file_ref(text);
DROP FUNCTION account_file_key(text,text);
DROP INDEX idx_accountlegacy_physical_key;
DROP FUNCTION account_file_key(text);

ALTER TABLE AccountLegacyUploadPaths DROP COLUMN StoragePrefix, DROP COLUMN ExpectedSize, DROP COLUMN DeleteDecided, DROP COLUMN DetachedRefs, DROP COLUMN ScopeId;
ALTER TABLE AccountFileWrites DROP COLUMN PreviouslyLinked;
