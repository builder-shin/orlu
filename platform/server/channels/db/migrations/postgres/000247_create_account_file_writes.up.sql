CREATE TABLE AccountFileWrites (
    Id varchar(26) PRIMARY KEY,
    OwnerId varchar(26) NOT NULL,
    FileId varchar(26) NOT NULL,
    StorageId varchar(64) NOT NULL,
    ObjectKey text GENERATED ALWAYS AS ('managed-files/' || Id) STORED UNIQUE,
    State text NOT NULL CHECK (State IN ('reserved','uploading','sealed','stored','aborting','discarding')),
    Generation bigint NOT NULL DEFAULT 1,
    LeaseUntil timestamptz NOT NULL DEFAULT (clock_timestamp() + interval '15 minutes'),
    UploadId text NOT NULL DEFAULT '',
    Parts jsonb NOT NULL DEFAULT '[]',
    Size bigint NOT NULL DEFAULT 0 CHECK (Size >= 0)
);
CREATE INDEX idx_accountfilewrites_owner_state ON AccountFileWrites (OwnerId, State, Id);
