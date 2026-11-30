-- Index ordinary relative spellings. A path that backtracks above its initial
-- component needs the two-argument lookup against the real backend prefix.
CREATE FUNCTION account_file_key(raw text) RETURNS text
IMMUTABLE STRICT PARALLEL SAFE LANGUAGE plpgsql AS $$
DECLARE
    component text;
    components text[] := ARRAY[]::text[];
BEGIN
    FOREACH component IN ARRAY string_to_array(raw, '/') LOOP
        IF component IN ('', '.') THEN
            CONTINUE;
        ELSIF component = '..' THEN
            IF cardinality(components) = 0 THEN RETURN NULL; END IF;
            components := components[1:cardinality(components)-1];
        ELSE
            components := array_append(components, component);
        END IF;
    END LOOP;
    RETURN NULLIF(array_to_string(components, '/'), '');
END $$;
-- Return a backend-relative key only when the actual prefix join stays inside it.
CREATE FUNCTION account_file_key(raw text, prefix text) RETURNS text
IMMUTABLE STRICT PARALLEL SAFE LANGUAGE sql AS $$
    SELECT CASE WHEN raw='' THEN NULL
                WHEN prefix='.' THEN account_file_key(raw)
                WHEN prefix='' THEN CASE WHEN left(raw,1)<>'/' THEN account_file_key(raw) END
                WHEN starts_with(k, prefix || '/') THEN substr(k,length(prefix)+2) END
    FROM (SELECT account_file_key(prefix || '/' || raw) AS k) joined
$$;
CREATE FUNCTION account_file_ref(raw text) RETURNS text
STABLE STRICT PARALLEL SAFE LANGUAGE sql AS $$
    SELECT account_file_key(raw,COALESCE(current_setting('orlu.file_prefix',true),''))
$$;
CREATE INDEX idx_fileinfo_physical_path ON FileInfo(account_file_key(Path));
CREATE INDEX idx_fileinfo_physical_preview ON FileInfo(account_file_key(PreviewPath));
CREATE INDEX idx_fileinfo_physical_thumbnail ON FileInfo(account_file_key(ThumbnailPath));
CREATE INDEX idx_fileinfo_noncanonical_paths ON FileInfo(Id) WHERE
    (Path<>'' AND account_file_key(Path) IS NULL) OR
    (PreviewPath<>'' AND account_file_key(PreviewPath) IS NULL) OR
    (ThumbnailPath<>'' AND account_file_key(ThumbnailPath) IS NULL);
ALTER TABLE FileInfo ADD COLUMN StorageId varchar(64);
CREATE TABLE AccountDeletionFileItems (
    JobId varchar(26) NOT NULL,
    ResourceId varchar(26) NOT NULL,
    Slot text NOT NULL,
    ObjectKey text NOT NULL,
    StorageId varchar(64) NOT NULL,
    ExpectedSize bigint CHECK (ExpectedSize >= 0),
    Done boolean NOT NULL DEFAULT false,
    PRIMARY KEY (JobId, ResourceId, Slot, ObjectKey)
);
CREATE INDEX idx_accountdeletionfileitems_key ON AccountDeletionFileItems(account_file_key(ObjectKey),StorageId);
CREATE INDEX idx_accountdeletionfileitems_resource ON AccountDeletionFileItems(ResourceId);
CREATE INDEX idx_accountdeletionfileitems_pending ON AccountDeletionFileItems(JobId,ResourceId,Slot,ObjectKey) WHERE NOT Done;

ALTER TABLE AccountFileWrites ADD COLUMN RepairJobId varchar(26), ADD COLUMN RepairKey text, ADD COLUMN RepairPostId varchar(26);
CREATE INDEX idx_accountfilewrites_repair ON AccountFileWrites(RepairJobId) WHERE RepairJobId IS NOT NULL;

-- This existing ledger outlives a metadata transaction and any remote request.
ALTER TABLE AccountLegacyUploadPaths
    ADD COLUMN StoragePrefix text,
    ADD COLUMN ExpectedSize bigint CHECK (ExpectedSize >= 0),
    ADD COLUMN DeleteDecided boolean NOT NULL DEFAULT false,
    ADD COLUMN DetachedRefs jsonb NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN ScopeId varchar(26) NOT NULL DEFAULT '';
CREATE INDEX idx_accountlegacy_physical_key ON AccountLegacyUploadPaths(StorageId,account_file_key(ObjectKey));
ALTER TABLE AccountFileWrites ADD COLUMN PreviouslyLinked boolean NOT NULL DEFAULT false;
-- ReportPart was assigned only by the successful publication transaction.
UPDATE AccountFileWrites SET PreviouslyLinked=true
WHERE State='discarding' AND Purpose='report' AND ReportPart IS NOT NULL
  AND ActorId='' AND SourceOwnerId='' AND SourceFileId='';

-- For 250 rows with no remaining source/actor obligation and no conclusive
-- publication marker, use the live-reference check before deleting any bytes.
-- Keep bound unpublished work in the journal for the source/actor's private job.
WITH ambiguous AS (
    DELETE FROM AccountFileWrites WHERE State='discarding' AND NOT PreviouslyLinked
      AND Purpose IN ('profile','archive-profile','session','report')
      AND ActorId='' AND SourceOwnerId='' AND SourceFileId=''
    RETURNING StorageId,ObjectKey,OwnerId,Size,FileId,Purpose
)
INSERT INTO AccountLegacyUploadPaths(StorageId,ObjectKey,OwnerId,ExpectedSize,ScopeId)
SELECT StorageId,ObjectKey,OwnerId,Size,CASE WHEN Purpose IN ('session','report') THEN FileId ELSE '' END FROM ambiguous;
