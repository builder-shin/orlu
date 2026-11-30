// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package model

import "encoding/base64"

const (
	AccountDeletionSystemAdmin         = "system_admin"
	AccountDeletionLastTeamAdmin       = "last_team_admin"
	AccountDeletionUnsupportedAuth     = "unsupported_auth"
	AccountDeletionOutgoingWebhook     = "outgoing_webhook"
	AccountDeletionNoResourceCustodian = "no_resource_custodian"
)

type AccountDeletionEligibility struct {
	Enabled   bool     `json:"enabled"`
	CanDelete bool     `json:"can_delete"`
	Blockers  []string `json:"blockers"`
}

type AccountDeletionRequest struct {
	Password string `json:"password"`
	MFACode  string `json:"mfa_code,omitempty"`
	Receipt  string `json:"receipt"`
}

// IsValidAccountDeletionReceipt accepts only the canonical encoding of a 32-byte secret.
func IsValidAccountDeletionReceipt(receipt string) bool {
	const size = 32
	if len(receipt) != base64.RawURLEncoding.EncodedLen(size) {
		return false
	}
	data, err := base64.RawURLEncoding.Strict().DecodeString(receipt)
	return err == nil && len(data) == size
}

type AccountDeletionStatus string

const (
	AccountDeletionPending    AccountDeletionStatus = "pending"
	AccountDeletionProcessing AccountDeletionStatus = "processing"
	AccountDeletionRetrying   AccountDeletionStatus = "retrying"
	AccountDeletionCompleted  AccountDeletionStatus = "completed"
)

// AccountDeletionStatusResponse is also the acknowledgment for an accepted request.
type AccountDeletionStatusResponse struct {
	Status      AccountDeletionStatus `json:"status"`
	RequestedAt int64                 `json:"requested_at"`
	CompletedAt int64                 `json:"completed_at,omitempty"`
	ExpiresAt   int64                 `json:"expires_at,omitempty"`
}
