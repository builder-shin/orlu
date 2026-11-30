// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package store

import "errors"

// ErrAccountDeletionLeaseLost covers a missing, unclaimable or stale job
// without disclosing its identity or state.
var ErrAccountDeletionLeaseLost = errors.New("account deletion job is not available to this worker")
