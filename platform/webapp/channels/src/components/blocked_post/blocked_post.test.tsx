// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {WebSocketEvents} from '@orlu/client';
import type {WebSocketMessages} from '@orlu/client';
import type {ChannelType} from '@orlu/types/channels';

import {UserTypes} from '@orlu/redux/action_types';
import {getMyPreferences} from '@orlu/redux/actions/preferences';
import {refreshUserBlocks, updateUserBlock} from '@orlu/redux/actions/user_blocks';
import {Client4} from '@orlu/redux/client';

import {handleEvent, reconnect} from 'actions/websocket_actions';

import {act, renderWithContext, screen, userEvent, waitFor} from 'tests/react_testing_utils';
import {TestHelper} from 'utils/test_helper';

import useBlockedPost from './blocked_post';

let mockEventStore: ReturnType<typeof renderWithContext>['store'];
jest.mock('stores/redux_store', () => ({
    ...jest.requireActual('stores/redux_store').default,
    dispatch: (action: Parameters<typeof mockEventStore.dispatch>[0]) => mockEventStore.dispatch(action),
    getState: () => mockEventStore.getState(),
}));

function TestPost({id, type = 'O'}: {id: string; type?: ChannelType}) {
    const protection = useBlockedPost({id, user_id: 'alice', channel_id: 'channel'}, type);
    return protection.concealed ? protection.placeholder : <p aria-label={`original ${id}`}>{`file ${id}`}</p>;
}

function deferred<T>() {
    let resolve!: (value: T) => void;
    const promise = new Promise<T>((resolvePromise) => {
        resolve = resolvePromise;
    });
    return {promise, resolve};
}

const actor = TestHelper.getUserMock({id: 'bob'});
const oldPreferences = [{user_id: actor.id, category: 'blocked_user', name: 'alice', value: 'true'}];
const state = {
    entities: {
        users: {currentUserId: actor.id, profiles: {[actor.id]: actor}},
        general: {config: {EnableBasicSafety: 'false'}},
    },
};

function changed(event: WebSocketMessages.PreferencesChanged['event'], marker = true) {
    handleEvent({
        event,
        broadcast: {user_id: actor.id},
        data: {
            user_blocks_changed: marker,
            preferences: JSON.stringify(oldPreferences),
        },
    } as WebSocketMessages.PreferencesChanged);
}

afterEach(() => jest.restoreAllMocks());

test('starts concealed, uses the latest primary snapshot after reversed events, and reveals only the selected shared post', async () => {
    const slow = deferred<{user_ids: string[]}>();
    const primary = jest.spyOn(Client4, 'getMyUserBlocks').
        mockReturnValueOnce(slow.promise).
        mockResolvedValueOnce({user_ids: ['alice']});

    const {store} = renderWithContext(
        <>
            <TestPost id='search'/>
            <TestPost id='thread'/>
            <TestPost
                id='old-direct'
                type='D'
            />
        </>,
        state,
    );
    mockEventStore = store;
    expect(screen.queryByLabelText('original search')).not.toBeInTheDocument();
    expect(screen.getByText('file old-direct')).toBeVisible();

    await act(async () => {
        const snapshot = store.dispatch(refreshUserBlocks());
        changed(WebSocketEvents.PreferencesDeleted);
        changed(WebSocketEvents.PreferencesChanged);
        slow.resolve({user_ids: []});
        await snapshot;
    });

    expect(primary).toHaveBeenCalledTimes(2);
    expect(screen.queryByLabelText('original search')).not.toBeInTheDocument();
    expect(screen.queryByLabelText('original thread')).not.toBeInTheDocument();
    await userEvent.click(screen.getAllByRole('button', {name: 'Show message'})[0]);
    expect(screen.getByText('file search')).toBeVisible();
    expect(screen.queryByText('file thread')).not.toBeInTheDocument();
});

test('a false WebSocket marker cannot apply an old preference and full sync and reconnect read current primary', async () => {
    const primary = jest.spyOn(Client4, 'getMyUserBlocks').mockResolvedValue({user_ids: []});
    jest.spyOn(Client4, 'getMyPreferences').mockResolvedValue(oldPreferences);
    const {store} = renderWithContext(<TestPost id='thread'/>, state);
    mockEventStore = store;
    await act(async () => {
        await store.dispatch(refreshUserBlocks());
        changed(WebSocketEvents.PreferencesChanged, false);
    });
    expect(primary).toHaveBeenCalledTimes(1);
    expect(screen.getByText('file thread')).toBeVisible();

    await act(async () => {
        await store.dispatch(getMyPreferences());
    });
    expect(primary).toHaveBeenCalledTimes(2);
    expect(screen.getByText('file thread')).toBeVisible();

    primary.mockResolvedValue({user_ids: ['alice']});
    await act(async () => reconnect());
    expect(await screen.findByRole('button', {name: 'Show message'})).toBeVisible();
});

test('discard an old actor response and refresh after unblocking while safety is off', async () => {
    const slow = deferred<{user_ids: string[]}>();
    jest.spyOn(Client4, 'getMyUserBlocks').
        mockReturnValueOnce(slow.promise).
        mockResolvedValueOnce({user_ids: ['alice']}).
        mockResolvedValueOnce({user_ids: []});
    const update = jest.spyOn(Client4, 'setUserBlock').mockResolvedValue({status: 'OK'});
    const {store} = renderWithContext(<TestPost id='thread'/>, state);

    await act(async () => {
        const oldSnapshot = store.dispatch(refreshUserBlocks());
        store.dispatch({type: UserTypes.RECEIVED_ME, data: TestHelper.getUserMock({id: 'carol'})});
        await store.dispatch(refreshUserBlocks());
        slow.resolve({user_ids: []});
        await oldSnapshot;
    });
    await waitFor(() => expect(screen.getByRole('button', {name: 'Show message'})).toBeVisible());

    await act(async () => {
        await store.dispatch(updateUserBlock('alice', false));
    });
    expect(update).toHaveBeenCalledWith('alice', false);
    expect(screen.getByText('file thread')).toBeVisible();
});

test('invalidates an allowed snapshot before GET and keeps shared content hidden on failure after PUT', async () => {
    const getBlocks = jest.spyOn(Client4, 'getMyUserBlocks').
        mockResolvedValueOnce({user_ids: ['unrelated']}).
        mockRejectedValueOnce(new Error('offline')).
        mockResolvedValueOnce({user_ids: ['alice', 'unrelated']});
    jest.spyOn(Client4, 'setUserBlock').mockResolvedValue({status: 'OK'});
    const {store} = renderWithContext(<TestPost id='post'/>, state);
    await act(async () => {
        await store.dispatch(refreshUserBlocks());
    });
    expect(screen.getByText('file post')).toBeVisible();
    await act(async () => {
        const result = await store.dispatch(updateUserBlock('alice', true));
        expect(result.data).toBe(true);
        expect(result.error).toBeDefined();
    });
    expect(store.getState().entities.preferences.userBlocks?.userIds).toEqual(['unrelated']);
    expect(screen.queryByText('file post')).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', {name: 'Try again'}));
    expect(await screen.findByRole('button', {name: 'Show message'})).toBeVisible();
    expect(getBlocks).toHaveBeenCalledTimes(3);
});

test('conceals prior visible content while reconciling a WebSocket block change', async () => {
    const refresh = deferred<{user_ids: string[]}>();
    const primary = jest.spyOn(Client4, 'getMyUserBlocks').
        mockResolvedValueOnce({user_ids: []}).
        mockReturnValueOnce(refresh.promise);
    const {store} = renderWithContext(<TestPost id='post'/>, state);
    mockEventStore = store;
    await act(async () => {
        await store.dispatch(refreshUserBlocks());
    });
    expect(screen.getByText('file post')).toBeVisible();
    act(() => changed(WebSocketEvents.PreferencesChanged));
    expect(screen.queryByText('file post')).not.toBeInTheDocument();

    primary.mockResolvedValueOnce({user_ids: ['alice']});
    await act(async () => refresh.resolve({user_ids: ['alice']}));
    expect(screen.getByRole('button', {name: 'Show message'})).toBeVisible();
});
