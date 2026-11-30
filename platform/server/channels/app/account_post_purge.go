// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"encoding/json"
	"errors"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func (a *App) purgeAccountPosts(r request.CTX, lease model.AccountDeletionLease, verified model.AccountFileNamespace) (bool, error) {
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
	batch, err := st.AccountDeletion().PurgePostBatch(r, lease, verified, "")
	if err != nil {
		return false, err
	}
	if batch.Done || batch.Token == "" {
		return batch.Done, nil
	}
	if err := a.publishPurgedPosts(r, batch, a.publishPostPurgeEvent); err != nil {
		return false, err
	}
	_, err = st.AccountDeletion().PurgePostBatch(r, lease, verified, batch.Token)
	return false, err
}

func (a *App) publishPostPurgeEvent(event *model.WebSocketEvent) error {
	a.Publish(event)
	return nil
}

func (a *App) publishPurgedPosts(r request.CTX, batch *model.AccountPostPurgeBatch, publish func(*model.WebSocketEvent) error) error {
	st := a.Srv().Store()
	if err := a.Srv().Platform().PurgePostPermalinks(); err != nil {
		return err
	}
	for _, f := range batch.Files {
		if err := st.FileInfo().FlushRetiredFile(r, f.ID, f.PostID); err != nil {
			return err
		}
	}

	for _, e := range batch.Posts {
		st.Reaction().InvalidateReactionsForPost(e.ID)
		a.Srv().Platform().InvalidateCacheForChannelPosts(e.ChannelID)
		a.Srv().Platform().InvalidateCacheForReadReceipts(e.ID)
		a.Srv().Platform().InvalidateCacheForTemporaryPost(e.ID)
		st.FileInfo().InvalidateFileInfosForPostCache(e.ID, false)
		st.FileInfo().InvalidateFileInfosForPostCache(e.ID, true)
		st.AutoTranslation().InvalidatePostTranslationEtag(e.ChannelID)
		if e.Kind == "refresh" {
			post, err := st.Post().GetSingle(r, e.ID, false)
			var missing *store.ErrNotFound
			if errors.As(err, &missing) {
				continue
			}
			if err != nil {
				return err
			}
			if post.OriginalId != "" || post.DeleteAt != 0 {
				continue
			}
			post.Metadata = &model.PostMetadata{}
			event := model.NewWebSocketEvent(model.WebsocketEventPostEdited, "", post.ChannelId, "", nil, "")
			if err := a.prepareWebsocketEventForPost(r, post, event); err != nil {
				return err
			}
			if err := publish(event); err != nil {
				return err
			}
			continue
		}
		p := &model.Post{Id: e.ID, ChannelId: e.ChannelID, RootId: e.RootID, CreateAt: e.CreateAt, UpdateAt: e.UpdateAt, DeleteAt: e.DeleteAt, Props: model.StringInterface{}, FileIds: model.StringArray{}, Metadata: &model.PostMetadata{}}
		eventType := model.WebsocketEventPostDeleted
		if e.Kind == "anchor" {
			eventType = model.WebsocketEventPostEdited
			p.Type = model.PostTypeAccountDeletedRoot
		}
		body, err := p.ToJSON()
		if err != nil {
			return err
		}
		event := model.NewWebSocketEvent(eventType, "", e.ChannelID, "", nil, "")
		event.Add("post", body)
		if err := publish(event); err != nil {
			return err
		}
	}
	for _, root := range batch.Threads {
		if err := a.publishAccountPurgeThread(r, root.ID, root.ChannelID, publish); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) publishAccountPurgeThread(r request.CTX, id, channelID string, publish func(*model.WebSocketEvent) error) error {
	st := a.Srv().Store()
	r = r.With(RequestContextWithMaster)
	ch, err := st.Channel().GetForConversationPolicy(r, channelID)
	if store.IsErrNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	allowPublic := ch.TeamId != "" && (ch.Type == model.ChannelTypeOpen || ch.Type == model.ChannelTypeOpenBoard) && !*a.Config().ComplianceSettings.Enable
	subscribers, err := st.AccountDeletion().PurgeThreadAudience(r, id, ch, allowPublic)
	if err != nil {
		return err
	}
	for _, membership := range subscribers {
		uid := membership.UserId
		thread, err := st.Thread().GetThreadForUser(r, membership, false, a.IsPostPriorityEnabled())
		if store.IsErrNotFound(err) {
			continue
		}
		if err != nil {
			return err
		}
		if thread.Post == nil || thread.Post.DeleteAt != 0 || thread.Post.ChannelId != ch.Id || thread.Post.Id != id {
			continue
		}
		// Apply normal display and recipient redaction before dropping derived
		// metadata. Only the primary post and thread fields belong in this event.
		a.sanitizeProfiles(thread.Participants, false)
		thread.Post.SanitizeNonIdentityProps()
		thread.Post.StripActionIntegrations()
		thread.Post = a.PreparePostForClient(r, thread.Post, &model.PreparePostForClientOpts{})
		var appErr *model.AppError
		thread.Post, _, appErr = a.SanitizePostMetadataForUser(r, thread.Post, uid)
		if appErr != nil {
			return appErr
		}
		thread.Post.Metadata = &model.PostMetadata{}
		data, err := json.Marshal(thread)
		if err != nil {
			return err
		}
		event := model.NewWebSocketEvent(model.WebsocketEventThreadUpdated, ch.TeamId, "", uid, nil, "")
		event.Add("thread", string(data))
		event.Add("previous_unread_mentions", thread.UnreadMentions)
		event.Add("previous_unread_replies", thread.UnreadReplies)
		a.markPostDeliveryForBroadcast(r, event, thread.Post)
		if err := publish(event); err != nil {
			return err
		}
	}
	return nil
}
