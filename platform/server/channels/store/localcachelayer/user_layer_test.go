// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package localcachelayer

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/channels/store/storetest"
	"github.com/builder-shin/orlu/platform/server/channels/store/storetest/mocks"
	"github.com/builder-shin/orlu/platform/server/platform/services/cache"
	cmocks "github.com/builder-shin/orlu/platform/server/platform/services/cache/mocks"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/mlog"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func TestUserStore(t *testing.T) {
	StoreTestWithSqlStore(t, storetest.TestUserStore)
}

func TestUserStoreCache(t *testing.T) {
	rctx := request.TestContext(t)

	fakeUserIds := []string{"123"}
	fakeUser := []*model.User{{
		Id:          "123",
		AuthData:    new("authData"),
		AuthService: "authService",
	}}
	logger := mlog.CreateConsoleTestLogger(t)

	t.Run("first call not cached, second cached and returning same data", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		gotUser, err := cachedStore.User().GetProfileByIds(rctx, fakeUserIds, &store.UserGetByIdsOpts{}, true)
		require.NoError(t, err)
		assert.Equal(t, fakeUser, gotUser)
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetProfileByIds", 1)

		_, _ = cachedStore.User().GetProfileByIds(rctx, fakeUserIds, &store.UserGetByIdsOpts{}, true)
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetProfileByIds", 1)
	})

	t.Run("first call not cached, second force not cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		gotUser, err := cachedStore.User().GetProfileByIds(rctx, fakeUserIds, &store.UserGetByIdsOpts{}, true)
		require.NoError(t, err)
		assert.Equal(t, fakeUser, gotUser)
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetProfileByIds", 1)

		_, _ = cachedStore.User().GetProfileByIds(rctx, fakeUserIds, &store.UserGetByIdsOpts{}, false)
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetProfileByIds", 2)
	})

	t.Run("first call not cached, invalidate, and then not cached again", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		gotUser, err := cachedStore.User().GetProfileByIds(rctx, fakeUserIds, &store.UserGetByIdsOpts{}, true)
		require.NoError(t, err)
		assert.Equal(t, fakeUser, gotUser)

		cachedStore.User().InvalidateProfileCacheForUser("123")

		_, _ = cachedStore.User().GetProfileByIds(rctx, fakeUserIds, &store.UserGetByIdsOpts{}, true)
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetProfileByIds", 2)
	})

	t.Run("should always return a copy of the stored data", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		storedUsers, err := mockStore.User().GetProfileByIds(rctx, fakeUserIds, &store.UserGetByIdsOpts{}, false)
		require.NoError(t, err)

		originalProps := make([]model.StringMap, len(storedUsers))

		for i := range storedUsers {
			originalProps[i] = storedUsers[i].NotifyProps
			storedUsers[i].NotifyProps = map[string]string{}
			storedUsers[i].NotifyProps["key"] = "somevalue"
		}

		cachedUsers, err := cachedStore.User().GetProfileByIds(rctx, fakeUserIds, &store.UserGetByIdsOpts{}, true)
		require.NoError(t, err)

		for i := range storedUsers {
			assert.Equal(t, storedUsers[i].Id, cachedUsers[i].Id)
		}

		cachedUsers, err = cachedStore.User().GetProfileByIds(rctx, fakeUserIds, &store.UserGetByIdsOpts{}, true)
		require.NoError(t, err)
		for i := range storedUsers {
			storedUsers[i].Props = model.StringMap{}
			storedUsers[i].Timezone = model.StringMap{}
			assert.Equal(t, storedUsers[i], cachedUsers[i])
			if storedUsers[i] == cachedUsers[i] {
				assert.Fail(t, "should be different pointers")
			}
			cachedUsers[i].NotifyProps["key"] = "othervalue"
			assert.NotEqual(t, storedUsers[i], cachedUsers[i])
		}

		for i := range storedUsers {
			storedUsers[i].NotifyProps = originalProps[i]
		}
	})

	t.Run("assert **model.User not passed", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		cmock := cmocks.NewCache(t)
		cmock.On("GetMulti", []string{"123"}, mock.MatchedBy(func(values []any) bool {
			if len(values) != 1 {
				return false
			}
			_, ok := values[0].(*model.User)
			return ok
		})).Return(nil)

		cachedStore.user.rootStore.userProfileByIdsCache = cmock

		_, err = cachedStore.User().GetProfileByIds(rctx, fakeUserIds, &store.UserGetByIdsOpts{}, true)
		require.NoError(t, err)
	})
}

func TestUserStoreGetAllProfiles(t *testing.T) {
	logger := mlog.CreateConsoleTestLogger(t)
	t.Run("first call not cached, second cached and returning same data", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		users, err := cachedStore.User().GetAllProfiles(&model.UserGetOptions{Page: 0, PerPage: 100})
		require.NoError(t, err)
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetAllProfiles", 1)

		users2, _ := cachedStore.User().GetAllProfiles(&model.UserGetOptions{Page: 0, PerPage: 100})
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetAllProfiles", 1)
		assert.Equal(t, users, users2)

		_, _ = cachedStore.User().GetAllProfiles(&model.UserGetOptions{Page: 2, PerPage: 1})
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetAllProfiles", 2)
		assert.Equal(t, users, users2)
	})

	t.Run("different page sizes aren't cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		_, _ = cachedStore.User().GetAllProfiles(&model.UserGetOptions{Page: 0, PerPage: 100})
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetAllProfiles", 1)

		_, _ = cachedStore.User().GetAllProfiles(&model.UserGetOptions{Page: 2, PerPage: 1})
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetAllProfiles", 2)

		_, _ = cachedStore.User().GetAllProfiles(&model.UserGetOptions{Page: 1, PerPage: 2})
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetAllProfiles", 3)
	})
}

func TestUserStoreProfilesInChannelCache(t *testing.T) {
	rctx := request.TestContext(t)
	fakeChannelId := "123"
	fakeUserId := "456"
	fakeMap := map[string]*model.User{
		fakeUserId: {Id: "456"},
	}
	logger := mlog.CreateConsoleTestLogger(t)

	t.Run("first call not cached, second cached and returning same data", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		gotMap, err := cachedStore.User().GetAllProfilesInChannel(rctx, fakeChannelId, true)
		require.NoError(t, err)
		assert.Equal(t, fakeMap, gotMap)
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetAllProfilesInChannel", 1)

		_, _ = cachedStore.User().GetAllProfilesInChannel(rctx, fakeChannelId, true)
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetAllProfilesInChannel", 1)
	})

	t.Run("first call not cached, second force not cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		gotMap, err := cachedStore.User().GetAllProfilesInChannel(rctx, fakeChannelId, true)
		require.NoError(t, err)
		assert.Equal(t, fakeMap, gotMap)
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetAllProfilesInChannel", 1)

		_, _ = cachedStore.User().GetAllProfilesInChannel(rctx, fakeChannelId, false)
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetAllProfilesInChannel", 2)
	})

	t.Run("first call not cached, invalidate by channel, and then not cached again", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		gotMap, err := cachedStore.User().GetAllProfilesInChannel(rctx, fakeChannelId, true)
		require.NoError(t, err)
		assert.Equal(t, fakeMap, gotMap)
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetAllProfilesInChannel", 1)

		cachedStore.User().InvalidateProfilesInChannelCache("123")

		_, _ = cachedStore.User().GetAllProfilesInChannel(rctx, fakeChannelId, true)
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetAllProfilesInChannel", 2)
	})

	t.Run("first call not cached, invalidate by user, and then not cached again", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		gotMap, err := cachedStore.User().GetAllProfilesInChannel(rctx, fakeChannelId, true)
		require.NoError(t, err)
		assert.Equal(t, fakeMap, gotMap)
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetAllProfilesInChannel", 1)

		cachedStore.User().InvalidateProfilesInChannelCacheByUser("456")

		_, _ = cachedStore.User().GetAllProfilesInChannel(rctx, fakeChannelId, true)
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetAllProfilesInChannel", 2)
	})
}

func TestUserStoreGetCache(t *testing.T) {
	rctx := request.TestContext(t)

	fakeUserId := "123"
	fakeUser := &model.User{
		Id:          "123",
		AuthData:    new("authData"),
		AuthService: "authService",
	}
	logger := mlog.CreateConsoleTestLogger(t)
	t.Run("primary read sees newly activated MFA despite a cached profile", func(t *testing.T) {
		mockStore := getMockStore(t)
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, getMockCacheProvider(), logger)
		require.NoError(t, err)
		backend, err := mockStore.User().Get(rctx, fakeUserId)
		require.NoError(t, err)
		initial, err := cachedStore.User().Get(rctx, fakeUserId)
		require.NoError(t, err)
		require.False(t, initial.MfaActive)
		backend.MfaActive = true
		fresh, err := cachedStore.User().Get(store.RequestContextWithMaster(rctx), fakeUserId)
		require.NoError(t, err)
		require.True(t, fresh.MfaActive)
	})

	t.Run("first call not cached, second cached and returning same data", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		gotUser, err := cachedStore.User().Get(rctx, fakeUserId)
		require.NoError(t, err)
		assert.Equal(t, fakeUser, gotUser)
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "Get", 1)

		_, _ = cachedStore.User().Get(rctx, fakeUserId)
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "Get", 1)
	})

	t.Run("first call not cached, invalidate, and then not cached again", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		gotUser, err := cachedStore.User().Get(rctx, fakeUserId)
		require.NoError(t, err)
		assert.Equal(t, fakeUser, gotUser)
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "Get", 1)

		cachedStore.User().InvalidateProfileCacheForUser("123")

		_, _ = cachedStore.User().Get(rctx, fakeUserId)
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "Get", 2)
	})

	t.Run("should always return a copy of the stored data", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		storedUser, err := mockStore.User().Get(rctx, fakeUserId)
		require.NoError(t, err)
		originalProps := storedUser.NotifyProps

		storedUser.NotifyProps = map[string]string{}
		storedUser.NotifyProps["key"] = "somevalue"

		cachedUser, err := cachedStore.User().Get(rctx, fakeUserId)
		require.NoError(t, err)
		assert.Equal(t, storedUser, cachedUser)

		storedUser.Props = model.StringMap{}
		storedUser.Timezone = model.StringMap{}
		cachedUser, err = cachedStore.User().Get(rctx, fakeUserId)
		require.NoError(t, err)
		assert.Equal(t, storedUser, cachedUser)
		if storedUser == cachedUser {
			assert.Fail(t, "should be different pointers")
		}
		cachedUser.NotifyProps["key"] = "othervalue"
		assert.NotEqual(t, storedUser, cachedUser)

		storedUser.NotifyProps = originalProps
	})

	t.Run("assert **model.User not passed", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		cmock := cmocks.NewCache(t)
		cmock.On("Get", "123", mock.AnythingOfType("*model.User")).Return(nil)

		cachedStore.user.rootStore.userProfileByIdsCache = cmock

		_, err = cachedStore.User().Get(rctx, fakeUserId)
		require.NoError(t, err)
	})
}

func TestUserStoreGetManyCache(t *testing.T) {
	rctx := request.TestContext(t)

	fakeUser := &model.User{
		Id:          "123",
		AuthData:    new("authData"),
		AuthService: "authService",
	}
	otherFakeUser := &model.User{
		Id:          "456",
		AuthData:    new("authData"),
		AuthService: "authService",
	}
	logger := mlog.CreateConsoleTestLogger(t)
	t.Run("first call not cached, second cached and returning same data", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		gotUsers, err := cachedStore.User().GetMany(rctx, []string{fakeUser.Id, otherFakeUser.Id})
		require.NoError(t, err)
		assert.Len(t, gotUsers, 2)
		assert.Contains(t, gotUsers, fakeUser)
		assert.Contains(t, gotUsers, otherFakeUser)

		gotUsers, err = cachedStore.User().GetMany(rctx, []string{fakeUser.Id, otherFakeUser.Id})
		require.NoError(t, err)
		assert.Len(t, gotUsers, 2)
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetMany", 1)
	})

	t.Run("first call not cached, invalidate one user, and then check that one is cached and one is fetched from db", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		gotUsers, err := cachedStore.User().GetMany(rctx, []string{fakeUser.Id, otherFakeUser.Id})
		require.NoError(t, err)
		assert.Len(t, gotUsers, 2)
		assert.Contains(t, gotUsers, fakeUser)
		assert.Contains(t, gotUsers, otherFakeUser)

		cachedStore.User().InvalidateProfileCacheForUser("123")

		gotUsers, err = cachedStore.User().GetMany(rctx, []string{fakeUser.Id, otherFakeUser.Id})
		require.NoError(t, err)
		assert.Len(t, gotUsers, 2)
		mockStore.User().(*mocks.UserStore).AssertCalled(t, "GetMany", mock.Anything, []string{"123"})
		mockStore.User().(*mocks.UserStore).AssertNumberOfCalls(t, "GetMany", 2)
	})
}

func TestProfileCacheDoesNotRefillAfterDeletion(t *testing.T) {
	s := getMockStore(t)
	layer, err := NewLocalCacheLayer(s, nil, nil, getMockCacheProvider(), mlog.CreateTestLogger(t))
	require.NoError(t, err)
	r := request.TestContext(t)
	id := model.NewId()
	read, resume := make(chan struct{}), make(chan struct{})
	users := s.User().(*mocks.UserStore)
	users.On("Get", mock.Anything, id).Run(func(mock.Arguments) { close(read); <-resume }).Return(&model.User{Id: id, Email: "old@example.com"}, nil).Once()
	users.On("Get", mock.Anything, id).Return((*model.User)(nil), store.NewErrNotFound("User", "")).Once()
	done := make(chan error, 1)
	go func() { _, err := layer.User().Get(r, id); done <- err }()
	<-read
	layer.User().InvalidateProfileCacheForUser(id)
	close(resume)
	require.NoError(t, <-done)
	_, err = layer.User().Get(r, id)
	require.True(t, store.IsErrNotFound(err), "a read started before deletion reinserted the old profile")
}

func TestSharedProfileFieldsCannotRefillAfterDeletion(t *testing.T) {
	st := getMockStore(t)
	d := &mocks.AccountDeletionStore{}
	d.On("FlushMetadataCaches", mock.Anything).Return(nil)
	st.On("AccountDeletion").Return(d)
	layer, err := NewLocalCacheLayer(st, nil, nil, getMockCacheProvider(), mlog.CreateTestLogger(t))
	require.NoError(t, err)
	id := model.NewId()
	f := st.PropertyField().(*mocks.PropertyFieldStore)
	read, resume := make(chan struct{}), make(chan struct{})
	f.On("GetForGroup", mock.Anything, id).Run(func(mock.Arguments) { close(read); <-resume }).Return([]*model.PropertyField{{CreatedBy: model.NewId()}}, nil).Once()
	f.On("GetForGroup", mock.Anything, id).Return([]*model.PropertyField{{}}, nil).Once()
	ctx := request.TestContext(t)
	done := make(chan error, 1)
	go func() { _, err := layer.PropertyField().GetForGroup(ctx, id); done <- err }()
	<-read
	require.NoError(t, layer.AccountDeletion().FlushMetadataCaches(id))
	close(resume)
	require.NoError(t, <-done)
	fields, err := layer.PropertyField().GetForGroup(ctx, id)
	require.NoError(t, err)
	require.Empty(t, fields[0].CreatedBy)
	unavailable := &cmocks.Cache{}
	unavailable.On("Purge").Return(context.DeadlineExceeded)
	layer.propertyFieldCache = unavailable
	require.ErrorIs(t, layer.AccountDeletion().FlushMetadataCaches(id), context.DeadlineExceeded)
}

func TestGroupRenameFencesOldChannelCacheFill(t *testing.T) {
	st := getMockStore(t)
	r := request.TestContext(t)
	layer, err := NewLocalCacheLayer(st, nil, nil, getMockCacheProvider(), mlog.CreateConsoleTestLogger(t))
	require.NoError(t, err)
	user := &model.User{Id: model.NewId(), Username: "renamed"}
	channel := &model.Channel{Id: model.NewId(), Type: model.ChannelTypeGroup, Name: model.NewId(), DisplayName: "new title"}
	old := *channel
	old.DisplayName = "old title"
	st.User().(*mocks.UserStore).On("Update", mock.Anything, user, false).Return(&model.UserUpdate{New: user, RenamedGroupIDs: []string{channel.Id}}, nil)
	st.Channel().(*mocks.ChannelStore).On("GetChannelOfType", mock.Anything, channel.Id, model.ChannelTypeGroup).Return(channel, nil)
	before := layer.metadataFills.generation.Load()
	layer.cacheMetadata(before, layer.channelByIdCache, channel.Id, &old)
	layer.cacheMetadata(before, layer.channelByNameCache, channel.Name, &old)
	_, err = layer.User().Update(r, user, false)
	require.NoError(t, err)
	for _, c := range []struct {
		cache cache.Cache
		key   string
	}{{layer.channelByIdCache, channel.Id}, {layer.channelByNameCache, channel.Name}} {
		layer.cacheMetadata(before, c.cache, c.key, &old)
		var value *model.Channel
		require.Error(t, c.cache.Get(c.key, &value))
	}
}
