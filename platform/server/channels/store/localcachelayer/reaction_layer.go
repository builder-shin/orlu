// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package localcachelayer

import (
	"bytes"
	"sync"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

type LocalCacheReactionStore struct {
	store.ReactionStore
	rootStore *LocalCacheStore
	// Invalidating any reaction key makes outstanding fills ineligible. No per-post history is retained.
	fillMu     sync.Mutex
	generation uint64
}

func (s *LocalCacheReactionStore) invalidateFills() {
	s.fillMu.Lock()
	s.generation++
	s.fillMu.Unlock()
}

func (s *LocalCacheReactionStore) handleClusterInvalidateReaction(msg *model.ClusterMessage) {
	s.invalidateFills()
	if bytes.Equal(msg.Data, clearCacheMessageData) {
		s.rootStore.reactionCache.Purge()
	} else {
		s.rootStore.reactionCache.Remove(string(msg.Data))
	}
}

func (s *LocalCacheReactionStore) Save(reaction *model.Reaction) (*model.Reaction, error) {
	defer s.InvalidateReactionsForPost(reaction.PostId)
	return s.ReactionStore.Save(reaction)
}

func (s *LocalCacheReactionStore) SaveWithContext(rctx request.CTX, reaction *model.Reaction) (*model.Reaction, error) {
	defer s.InvalidateReactionsForPost(reaction.PostId)
	return s.ReactionStore.SaveWithContext(rctx, reaction)
}

func (s *LocalCacheReactionStore) Delete(reaction *model.Reaction) (*model.Reaction, error) {
	defer s.InvalidateReactionsForPost(reaction.PostId)
	return s.ReactionStore.Delete(reaction)
}

func (s *LocalCacheReactionStore) GetForPost(postId string, allowFromCache bool) ([]*model.Reaction, error) {
	if !allowFromCache {
		return s.ReactionStore.GetForPost(postId, false)
	}

	var reaction []*model.Reaction
	if err := s.rootStore.doStandardReadCache(s.rootStore.reactionCache, postId, &reaction); err == nil {
		return reaction, nil
	}

	s.fillMu.Lock()
	generation := s.generation
	s.fillMu.Unlock()
	reaction, err := s.ReactionStore.GetForPost(postId, false)
	if err != nil {
		return nil, err
	}

	s.fillMu.Lock()
	if generation == s.generation {
		s.rootStore.doStandardAddToCache(s.rootStore.reactionCache, postId, reaction)
	}
	s.fillMu.Unlock()

	return reaction, nil
}

func (s *LocalCacheReactionStore) DeleteAllWithEmojiName(rctx request.CTX, emojiName string) error {
	// This could be improved. Right now we just clear the whole
	// cache because we don't have a way find what post Ids have this emoji name.
	defer s.clear()
	return s.ReactionStore.DeleteAllWithEmojiName(rctx, emojiName)
}

func (s *LocalCacheReactionStore) InvalidateReactionsForPost(postID string) {
	s.invalidateFills()
	s.rootStore.doInvalidateCacheCluster(s.rootStore.reactionCache, postID, nil)
}

func (s *LocalCacheReactionStore) clear() {
	s.invalidateFills()
	s.rootStore.doClearCacheCluster(s.rootStore.reactionCache)
}
