// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import type {Post} from '@orlu/types/posts';

import {createPost as createSharedPost} from '@orlu/redux/actions/posts';
import {Client4} from '@orlu/redux/client';

import {setGlobalItem} from 'actions/storage';
import {getGlobalItem} from 'selectors/storage';

import {act, renderWithContext} from 'tests/react_testing_utils';
import {TestHelper} from 'utils/test_helper';

import {createPost} from './post_actions';

test.each([
    ['true', 'O', 'app.safety_filter.blocked', 400],
    ['false', 'D', 'app.user_block.direct_unavailable', 403],
] as const)('safety %s on channel type %s preserves the persisted draft on a deferred rejection', async (flag, type, id, code) => {
    const blocked = {server_error_id: id, message: 'Not sent', status_code: code};
    let reject!: (error: unknown) => void;
    const request = new Promise<Post>((_resolve, rejectRequest) => {
        reject = rejectRequest;
    });
    const submit = jest.spyOn(Client4, 'createPost').mockReturnValue(request);
    try {
        const channel = TestHelper.getChannelMock({id: 'channel', type});
        const post = TestHelper.getPostMock({channel_id: channel.id, user_id: 'current', message: 'Keep this draft', type: ''});
        const {store} = renderWithContext(<div/>, {
            entities: {
                general: {config: {EnableBasicSafety: flag}},
                channels: {channels: {[channel.id]: channel}},
                users: {currentUserId: post.user_id},
            },
        });

        await act(async () => {
            store.dispatch(setGlobalItem('draft_channel', {message: post.message}));
            const completion = store.dispatch(createPost(post, []));
            expect(getGlobalItem(store.getState(), 'draft_channel', null)).toEqual({message: post.message});
            reject(blocked);
            const result = await completion;
            expect(result.error).toEqual(blocked);
            expect(getGlobalItem(store.getState(), 'draft_channel', null)).toEqual({message: post.message});
        });
    } finally {
        submit.mockRestore();
    }
});

test('a delayed successful send does not clear a newer persisted draft', async () => {
    let resolve!: (post: Post) => void;
    const request = new Promise<Post>((resolveRequest) => {
        resolve = resolveRequest;
    });
    const submit = jest.spyOn(Client4, 'createPost').mockReturnValue(request);
    try {
        const channel = TestHelper.getChannelMock({id: 'channel', type: 'O'});
        const post = TestHelper.getPostMock({channel_id: channel.id, user_id: 'current', message: 'Submitted draft', type: ''});
        const {store} = renderWithContext(<div/>, {
            entities: {
                general: {config: {EnableBasicSafety: 'true'}},
                channels: {channels: {[channel.id]: channel}},
                users: {currentUserId: post.user_id},
            },
        });

        await act(async () => {
            const initialDraft = setGlobalItem('draft_channel', {message: post.message});
            initialDraft.data.timestamp = new Date(1);
            store.dispatch(initialDraft);
            const completion = store.dispatch(createPost(post, []));
            const newDraft = setGlobalItem('draft_channel', {message: 'New draft'});
            newDraft.data.timestamp = new Date(2);
            store.dispatch(newDraft);
            resolve(post);
            const result = await completion;
            expect(result.data?.created).toBe(true);
            expect(getGlobalItem(store.getState(), 'draft_channel', null)).toEqual({message: 'New draft'});
        });
    } finally {
        submit.mockRestore();
    }
});

test('shared post creation returns a real server rejection to callers that bypass the composer', async () => {
    const error = {server_error_id: 'app.safety_filter.blocked', message: 'Not sent', status_code: 400};
    const submit = jest.spyOn(Client4, 'createPost').mockRejectedValue(error);
    try {
        const channel = TestHelper.getChannelMock({id: 'channel', type: 'O'});
        const post = TestHelper.getPostMock({channel_id: channel.id, user_id: 'current', type: ''});
        const {store} = renderWithContext(<div/>, {
            entities: {
                general: {config: {EnableBasicSafety: 'true'}},
                channels: {channels: {[channel.id]: channel}},
                users: {currentUserId: post.user_id},
            },
        });

        await act(async () => {
            const response = await store.dispatch(createSharedPost(post));
            expect(response.error).toEqual(error);
        });
    } finally {
        submit.mockRestore();
    }
});
