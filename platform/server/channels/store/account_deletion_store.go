// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package store

import "errors"

// ErrAccountDeletionLeaseLost covers a missing, unclaimable or stale job
// without disclosing its identity or state.
var ErrAccountDeletionLeaseLost = errors.New("account deletion job is not available to this worker")

var ErrAccountDeletionPending = errors.New("account is pending deletion")
var ErrAccountDeletionAdminRequired = errors.New("pending account deletion requires an active administrator")
var ErrLastSystemAdmin = errors.New("cannot remove last active system administrator role")
