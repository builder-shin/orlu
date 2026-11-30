// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package model

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAccountDeletionStatusWireFormat(t *testing.T) {
	for _, tc := range []struct {
		response AccountDeletionStatusResponse
		want     string
	}{
		{AccountDeletionStatusResponse{Status: AccountDeletionPending, RequestedAt: 10}, `{"status":"pending","requested_at":10}`},
		{AccountDeletionStatusResponse{Status: AccountDeletionProcessing, RequestedAt: 10}, `{"status":"processing","requested_at":10}`},
		{AccountDeletionStatusResponse{Status: AccountDeletionRetrying, RequestedAt: 10}, `{"status":"retrying","requested_at":10}`},
		{AccountDeletionStatusResponse{Status: AccountDeletionCompleted, RequestedAt: 10, CompletedAt: 20, ExpiresAt: 2592000020}, `{"status":"completed","requested_at":10,"completed_at":20,"expires_at":2592000020}`},
	} {
		b, err := json.Marshal(tc.response)
		require.NoError(t, err)
		require.JSONEq(t, tc.want, string(b))
	}
}
