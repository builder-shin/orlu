ALTER TABLE AccountFileWrites
    ADD COLUMN Purpose text NOT NULL DEFAULT 'original',
    ADD COLUMN ActorId varchar(26) NOT NULL DEFAULT '',
    ADD COLUMN ChannelId varchar(26) NOT NULL DEFAULT '',
    ADD COLUMN SourceFileId varchar(26) NOT NULL DEFAULT '',
    ADD COLUMN SourceOwnerId varchar(26) NOT NULL DEFAULT '';
CREATE INDEX idx_accountfilewrites_source ON AccountFileWrites (SourceOwnerId, Id) WHERE SourceOwnerId <> '';
CREATE INDEX idx_accountfilewrites_actor ON AccountFileWrites (ActorId, Id) WHERE ActorId <> '';
ALTER TABLE FileInfo ADD COLUMN PayloadOwnerId varchar(26);
CREATE INDEX idx_fileinfo_payload_owner ON FileInfo (PayloadOwnerId) WHERE PayloadOwnerId IS NOT NULL;
ALTER TABLE Users ADD COLUMN ProfileWriteId varchar(26);
ALTER TABLE AccountFileWrites DROP CONSTRAINT accountfilewrites_state_check,
    ADD CONSTRAINT accountfilewrites_state_check CHECK (State IN ('reserved','uploading','sealed','stored','aborting','discarding','linked'));
ALTER TABLE FileInfo ADD COLUMN ImportUploadId varchar(26);
CREATE UNIQUE INDEX idx_fileinfo_import_upload ON FileInfo (ImportUploadId) WHERE ImportUploadId IS NOT NULL;
CREATE TABLE AccountLegacyUploadPaths (
    ObjectKey text NOT NULL,
    OwnerId varchar(26) NOT NULL,
    StorageId varchar(64) NOT NULL,
    PRIMARY KEY (StorageId, ObjectKey)
);
CREATE INDEX idx_accountlegacyuploadpaths_owner ON AccountLegacyUploadPaths (OwnerId);
ALTER TABLE AccountFileWrites ADD COLUMN ReportPart integer;
CREATE UNIQUE INDEX idx_accountfilewrites_report_part ON AccountFileWrites (FileId,ReportPart)
    WHERE Purpose='report' AND State='linked';
