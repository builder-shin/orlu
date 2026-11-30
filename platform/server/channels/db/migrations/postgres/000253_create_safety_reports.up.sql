CREATE TABLE IF NOT EXISTS SafetyReports (
    Id varchar(26) PRIMARY KEY,
    ReporterId varchar(26) NOT NULL,
    TargetId varchar(26) NOT NULL DEFAULT '',
    ReviewerId varchar(26) NOT NULL DEFAULT '',
    PostId varchar(26) NOT NULL DEFAULT '',
    ReportedUpdateAt bigint NOT NULL,
    NormalizedUpdateAt bigint NOT NULL DEFAULT 0,
    Reason varchar(32) NOT NULL,
    Comment varchar(2000) NOT NULL DEFAULT '',
    Status varchar(12) NOT NULL DEFAULT 'pending',
    PendingHide jsonb,
    PendingResult varchar(500) NOT NULL DEFAULT '',
    PendingAction varchar(24) NOT NULL DEFAULT '',
    Outcome varchar(24) NOT NULL DEFAULT 'none',
    Result varchar(500) NOT NULL DEFAULT '',
    CreateAt bigint NOT NULL,
    FirstResponseAt bigint NOT NULL DEFAULT 0,
    ClosedAt bigint NOT NULL DEFAULT 0
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_safety_reports_open ON SafetyReports(ReporterId, PostId) WHERE ClosedAt=0 AND PostId<>'';
CREATE INDEX IF NOT EXISTS idx_safety_reports_reporter_created ON SafetyReports(ReporterId, CreateAt DESC, Id);
CREATE INDEX IF NOT EXISTS idx_safety_reports_closed ON SafetyReports(ClosedAt, Id) WHERE ClosedAt>0;
CREATE INDEX IF NOT EXISTS idx_safety_reports_target ON SafetyReports(TargetId) WHERE TargetId<>'';
CREATE INDEX IF NOT EXISTS idx_safety_reports_reviewer ON SafetyReports(ReviewerId) WHERE ReviewerId<>'';
CREATE INDEX IF NOT EXISTS idx_safety_reports_post ON SafetyReports(PostId) WHERE PostId<>'';
