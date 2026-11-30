// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package model

// JobTypeAccountDeletion is reserved for the private deletion store.
// Keep it out of AllJobTypes and the generic worker registry.
const JobTypeAccountDeletion = "account_deletion"

const (
	AccountDeletionPhaseFrozen    = "frozen"
	AccountDeletionErrorTransient = "transient"
)

// AccountDeletionLease fences writes to a private job. Until is informational;
// the store checks the persisted expiry against the primary database clock.
type AccountDeletionLease struct {
	JobID      string `json:"-"`
	Owner      string `json:"-"`
	Generation int64  `json:"-"`
	Until      int64  `json:"-"`
}

// AccountDeletionProgress is for the internal worker only. The status API uses
// AccountDeletionStatusResponse, which carries no identity or worker state.
type AccountDeletionProgress struct {
	Status AccountDeletionStatus `json:"-"`
	Lease  AccountDeletionLease  `json:"-"`
	UserID string                `json:"-"`
	Phase  string                `json:"-"`
	Cursor string                `json:"-"`
}

// AccountPostPurgeBatch is the commit-to-notification checkpoint of one private
// deletion job. Only routing and timing fields are persisted, never post bodies.
type AccountPostPurgeBatch struct {
	Token   string
	Posts   []AccountPostPurgeEvent
	Threads []AccountPostPurgeThread
	Files   []AccountPostPurgeFile
	Done    bool
}
type AccountPostPurgeThread struct{ ID, ChannelID string }
type AccountPostPurgeFile struct{ ID, PostID string }
type AccountPostPurgeEvent struct {
	ID, ChannelID, RootID, Kind  string
	CreateAt, UpdateAt, DeleteAt int64
}

const PostTypeAccountDeletedRoot = "account_deleted_root"

// AccountMetadataPurgeBatch carries only private routing information required
// to replay committed invalidations until their matching token is acknowledged.
type AccountMetadataPurgeBatch struct {
	BlockOwners     []string `json:",omitempty"`
	SafetyReportID  string   `json:",omitempty"`
	SafetyHideToken string   `json:",omitempty"`
	// Rehydrate effects from the report. File paths and text never enter the job.
	SafetyHide *SafetyHideWork `json:"-"`
	Token      string
	UserID     string
	Channels   []string
	Final      bool
	ChangedAt  int64
}
