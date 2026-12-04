CREATE TABLE IF NOT EXISTS Huddles (
    Id varchar(26) PRIMARY KEY,
    ChannelId varchar(26) NOT NULL,
    TeamId varchar(26) NOT NULL DEFAULT '',
    CreatorId varchar(26) NOT NULL,
    PostId varchar(26) NOT NULL DEFAULT '',
    CreateAt bigint NOT NULL,
    EndAt bigint NOT NULL DEFAULT 0
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_huddles_active_channel ON Huddles(ChannelId) WHERE EndAt=0;

CREATE TABLE IF NOT EXISTS HuddleParticipants (
    HuddleId varchar(26) NOT NULL,
    UserId varchar(26) NOT NULL,
    SfuSessionId varchar(128) NOT NULL DEFAULT '',
    JoinAt bigint NOT NULL,
    LeaveAt bigint NOT NULL DEFAULT 0,
    LastSeenAt bigint NOT NULL DEFAULT 0,
    Muted boolean NOT NULL DEFAULT false,
    Tracks jsonb NOT NULL DEFAULT '{}',
    SfuMids jsonb NOT NULL DEFAULT '[]',
    PRIMARY KEY (HuddleId, UserId, JoinAt)
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_huddle_participants_active_user ON HuddleParticipants(UserId) WHERE LeaveAt=0;
CREATE INDEX IF NOT EXISTS idx_huddle_participants_last_seen ON HuddleParticipants(LastSeenAt) WHERE LeaveAt=0;
