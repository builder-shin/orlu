// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"encoding/json"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func (a *App) deletionRemoteEnabled() bool {
	cfg := a.Config().ConnectedWorkspacesSettings
	return *cfg.EnableSharedChannels || *cfg.EnableRemoteClusterService
}

// The private worker may retry this operation after any database commit or
// dropped notification. No public route accepts a job ID, UID or an ack.
func (a *App) purgeAccountMetadata(r request.CTX, lease model.AccountDeletionLease, verified model.AccountFileNamespace) (bool, error) {
	if a.deletionRemoteEnabled() {
		return false, store.ErrAccountDeletionConflict
	}
	_, actual, err := a.rawFileNamespace()
	if err != nil {
		return false, err
	}
	if actual != verified {
		return false, store.ErrFileWriteFenced
	}
	r = r.With(RequestContextWithMaster)
	st := a.Srv().Store()
	d := st.AccountDeletion()
	owner, err := d.MetadataOwner(r, lease)
	if err != nil {
		return false, err
	}
	for _, done := range a.Srv().cancelSourceImports(owner) {
		select {
		case <-done:
		case <-r.Context().Done():
			return false, r.Context().Err()
		}
	}
	batch, err := d.PurgeMetadataBatch(r, lease, verified, "")
	if err != nil || batch.Token == "" {
		return false, err
	}
	if batch.SafetyHide != nil {
		if err := a.publishSafetyHideEffects(r, batch.SafetyHide); err != nil {
			return false, err
		}
	}
	for _, id := range batch.BlockOwners {
		if err := a.Srv().Platform().PublishAccountDeletionEvent(r.Context(), userBlockPreferenceEvent(id, batch.UserID, false)); err != nil {
			return false, err
		}
	}
	for _, id := range batch.Channels {
		ch, err := st.Channel().GetForConversationPolicy(r, id)
		if store.IsErrNotFound(err) {
			continue
		}
		if err != nil {
			return false, err
		}
		// The policy projection omits the name and settings clients replace
		// on channel_updated. Include backing channel types in the primary read.
		ch, err = st.Channel().GetChannelOfType(r, id, ch.Type)
		if err != nil {
			return false, err
		}
		a.Srv().Platform().InvalidateCacheForChannel(ch)
		a.invalidateCacheForChannelMembers(id)
		a.invalidateCacheForChannelMembersNotifyProps(id)
		if ch.IsGroupOrDirect() {
			event := model.NewWebSocketEvent(model.WebsocketEventChannelUpdated, "", id, "", nil, "")
			encoded, err := json.Marshal(ch)
			if err != nil {
				return false, err
			}
			event.Add("channel", string(encoded))
			if err := a.Srv().Platform().PublishAccountDeletionEvent(r.Context(), event); err != nil {
				return false, err
			}
		}
	}
	if batch.Final {
		if err := a.Srv().Platform().ClearUserSessionCacheWithError(batch.UserID); err != nil {
			return false, err
		}
		a.InvalidateCacheForUser(batch.UserID)
		a.invalidateCacheForUserTeams(batch.UserID)
		if err := d.FlushMetadataCaches(batch.UserID); err != nil {
			return false, err
		}
		if err := a.Srv().Platform().RemoveDeletedUserStatus(batch.UserID); err != nil {
			return false, err
		}
		err = a.finalizeNotifiedDeletion(r, d, lease, batch)
		return err == nil, err
	}
	_, err = d.PurgeMetadataBatch(r, lease, verified, batch.Token)
	return false, err
}

func (a *App) finalizeNotifiedDeletion(r request.CTX, d store.AccountDeletionStore, lease model.AccountDeletionLease, batch *model.AccountMetadataPurgeBatch) error {
	for _, event := range a.updatedUserEvents(&model.User{Id: batch.UserID, DeleteAt: batch.ChangedAt, UpdateAt: batch.ChangedAt}) {
		if err := a.Srv().Platform().PublishAccountDeletionEvent(r.Context(), event); err != nil {
			return err
		}
	}
	return d.FinalizeDeletion(r, lease, batch.Token)
}
