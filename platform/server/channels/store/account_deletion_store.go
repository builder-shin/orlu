// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package store

import "errors"

// ErrAccountDeletionLeaseLost covers a missing, unclaimable or stale job
// without disclosing its identity or state.
var ErrAccountDeletionLeaseLost = errors.New("account deletion job is not available to this worker")

var ErrAccountDeletionPostCommit = errors.New("account deletion accepted; cache invalidation must be retried")
var ErrAccountDeletionConflict = errors.New("account deletion request conflicts with an existing request")
var ErrAccountDeletionDenied = errors.New("account deletion is not authorized")
var ErrAccountDeletionUncertain = errors.New("account deletion commit could not be confirmed")
var ErrAccountDeletionFailed = errors.New("account deletion transaction failed")

var ErrConversationReadOnly = errors.New("account deletion conversation is read-only")

var ErrAccountDeletionPending = errors.New("account is pending deletion")
var ErrAccountDeletionAdminRequired = errors.New("pending account deletion requires an active administrator")
var ErrLastSystemAdmin = errors.New("cannot remove last active system administrator role")
