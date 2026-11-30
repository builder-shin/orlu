// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package localcachelayer

import (
	"bytes"
	"fmt"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
)

type LocalCacheFileInfoStore struct {
	store.FileInfoStore
	rootStore *LocalCacheStore
}

func (s *LocalCacheFileInfoStore) handleClusterInvalidateFileInfo(msg *model.ClusterMessage) {
	if bytes.Equal(msg.Data, clearCacheMessageData) {
		s.rootStore.fileInfoCache.Purge()
		return
	}
	s.rootStore.fileInfoCache.Remove(string(msg.Data))
}

func (s LocalCacheFileInfoStore) GetForPost(postId string, readFromMaster, includeDeleted, allowFromCache bool) ([]*model.FileInfo, error) {
	if !allowFromCache {
		return s.FileInfoStore.GetForPost(postId, readFromMaster, includeDeleted, allowFromCache)
	}

	cacheKey := postId
	if includeDeleted {
		cacheKey += "_deleted"
	}

	var fileInfo []*model.FileInfo
	if err := s.rootStore.doStandardReadCache(s.rootStore.fileInfoCache, cacheKey, &fileInfo); err == nil {
		return fileInfo, nil
	}

	fileInfos, err := s.FileInfoStore.GetForPost(postId, readFromMaster, includeDeleted, allowFromCache)
	if err != nil {
		return nil, err
	}

	if len(fileInfos) > 0 {
		s.rootStore.doStandardAddToCache(s.rootStore.fileInfoCache, cacheKey, fileInfos)
	}

	return fileInfos, nil
}

func (s LocalCacheFileInfoStore) GetByIds(ids []string, includeDeleted, allowFromCache, readFromMaster bool) ([]*model.FileInfo, error) {
	if readFromMaster {
		return s.FileInfoStore.GetByIds(ids, includeDeleted, false, readFromMaster)
	}

	if !allowFromCache {
		return s.FileInfoStore.GetByIds(ids, includeDeleted, allowFromCache, readFromMaster)
	}

	var fileIdsToFetch []string
	var fileInfos []*model.FileInfo

	for _, fileId := range ids {
		cacheKey := fmt.Sprintf("%s_%t", fileId, includeDeleted)

		var fileInfo *model.FileInfo
		if err := s.rootStore.doStandardReadCache(s.rootStore.fileInfoCache, cacheKey, &fileInfo); err == nil {
			fileInfos = append(fileInfos, fileInfo)
		} else {
			fileIdsToFetch = append(fileIdsToFetch, fileId)
		}
	}

	if len(fileIdsToFetch) > 0 {
		fetchedFileInfos, err := s.FileInfoStore.GetByIds(fileIdsToFetch, includeDeleted, false, readFromMaster)
		if err != nil {
			return nil, err
		}

		for _, fileInfo := range fetchedFileInfos {
			cacheKey := fmt.Sprintf("%s_%t", fileInfo.Id, includeDeleted)
			s.rootStore.doStandardAddToCache(s.rootStore.fileInfoCache, cacheKey, fileInfo)
			fileInfos = append(fileInfos, fileInfo)
		}
	}

	return fileInfos, nil
}

func (s LocalCacheFileInfoStore) ClearCaches() {
	s.rootStore.fileInfoCache.Purge()
	if s.rootStore.metrics != nil {
		s.rootStore.metrics.IncrementMemCacheInvalidationCounter(s.rootStore.fileInfoCache.Name())
	}
}

func (s LocalCacheFileInfoStore) InvalidateFileInfosForPostCache(postId string, deleted bool) {
	cacheKey := postId
	if deleted {
		cacheKey += "_deleted"
	}
	s.rootStore.doInvalidateCacheCluster(s.rootStore.fileInfoCache, cacheKey, nil)
	if s.rootStore.metrics != nil {
		s.rootStore.metrics.IncrementMemCacheInvalidationCounter(s.rootStore.fileInfoCache.Name())
	}
}

func (s LocalCacheFileInfoStore) GetStorageUsage(allowFromCache, includeDeleted bool) (int64, error) {
	storageUsageKey := "storage_usage"
	if includeDeleted {
		storageUsageKey += "_deleted"
	}

	if !allowFromCache {
		usage, err := s.FileInfoStore.GetStorageUsage(allowFromCache, includeDeleted)
		if err != nil {
			return 0, err
		}

		s.rootStore.doStandardAddToCache(s.rootStore.fileInfoCache, storageUsageKey, usage)
		return usage, nil
	}

	var usage int64
	if err := s.rootStore.doStandardReadCache(s.rootStore.fileInfoCache, storageUsageKey, &usage); err == nil {
		return usage, nil
	}

	usage, err := s.FileInfoStore.GetStorageUsage(allowFromCache, includeDeleted)
	if err != nil {
		return 0, err
	}

	s.rootStore.doStandardAddToCache(s.rootStore.fileInfoCache, storageUsageKey, usage)
	return usage, nil
}

func (s LocalCacheFileInfoStore) InvalidateFilePaths(fileID, postID string) {
	for _, deleted := range []bool{false, true} {
		s.rootStore.doInvalidateCacheCluster(s.rootStore.fileInfoCache, fmt.Sprintf("%s_%t", fileID, deleted), nil)
		if postID != "" {
			s.InvalidateFileInfosForPostCache(postID, deleted)
		}
	}
}

func (s LocalCacheFileInfoStore) RetireFiles(r request.CTX, scope model.AccountFileRemoval, files []*model.FileInfo) (*model.AccountFileRetirement, error) {
	retired, err := s.FileInfoStore.RetireFiles(r, scope, files)
	if err == nil {
		for _, f := range retired.Files {
			s.InvalidateFilePaths(f.ID, f.PostID)
		}
	}
	return retired, err
}

func (s LocalCacheFileInfoStore) FlushRetiredFile(r request.CTX, fileID, postID string) error {
	if err := s.FileInfoStore.FlushRetiredFile(r, fileID, postID); err != nil {
		return err
	}
	s.InvalidateFilePaths(fileID, postID)
	return nil
}
func (s LocalCacheFileInfoStore) CommitLegacyPostFiles(r request.CTX, p *model.Post, files []*model.FileInfo, ns model.AccountFileNamespace, exists model.AccountFileExists) ([]*model.FileInfo, error) {
	saved, err := s.FileInfoStore.CommitLegacyPostFiles(r, p, files, ns, exists)
	if err == nil {
		for _, f := range saved {
			s.InvalidateFilePaths(f.Id, p.Id)
		}
	}
	return saved, err
}
