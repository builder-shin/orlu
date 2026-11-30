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
