// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package localcachelayer

import (
	"sync"
	"sync/atomic"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/platform/services/cache"
)

// These projections carry account-linked fields in other users' shared
// records. A final purge advances one process-local generation. Ordinary
// reads can overlap file deletion and never retain their old SQL snapshot.
type metadataCacheFills struct {
	mu         sync.RWMutex
	generation atomic.Uint64
}

func (s *LocalCacheStore) cacheMetadata(generation uint64, c cache.Cache, key string, value any) {
	s.metadataFills.mu.RLock()
	defer s.metadataFills.mu.RUnlock()
	if s.metadataFills.generation.Load() == generation {
		s.doStandardAddToCache(c, key, value)
	}
}

type accountDeletionCache struct {
	store.AccountDeletionStore
	root *LocalCacheStore
}

func (s LocalCacheStore) AccountDeletion() store.AccountDeletionStore {
	return accountDeletionCache{AccountDeletionStore: s.Store.AccountDeletion(), root: &s}
}

func (s accountDeletionCache) FlushMetadataCaches(userID string) error {
	if err := s.AccountDeletionStore.FlushMetadataCaches(userID); err != nil {
		return err
	}
	r := s.root
	r.metadataFills.mu.Lock()
	defer r.metadataFills.mu.Unlock()
	r.metadataFills.generation.Add(1)
	r.user.userProfileByIdsMut.Lock()
	defer r.user.userProfileByIdsMut.Unlock()
	r.user.profileGeneration++
	delete(r.user.userProfileByIdsInvalidations, userID)
	for _, c := range []cache.Cache{
		r.userProfileByIdsCache, r.allUserCache, r.profilesInChannelCache,
		r.channelByIdCache, r.channelByNameCache, r.channelMembersForUserCache, r.channelMembersNotifyPropsCache,
		r.emojiCacheById, r.termsOfServiceCache, r.propertyFieldCache, r.contentFlaggingCache, r.teamAllTeamIdsForUserCache,
		r.webhookCache, r.userPropertyValuesEpochCache, r.userAttributesCache, r.sessionAttributeCache, r.userAutoTranslationCache,
	} {
		if err := c.Purge(); err != nil {
			return err
		}
	}
	return nil
}
