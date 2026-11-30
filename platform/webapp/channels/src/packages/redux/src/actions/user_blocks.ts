// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {ServerError} from '@orlu/types/errors';
import type {UserBlockState} from '@orlu/types/safety';
import type {GlobalState} from '@orlu/types/store';

import {PreferenceTypes} from '@orlu/redux/action_types';
import {Client4} from '@orlu/redux/client';
import {getConfig} from '@orlu/redux/selectors/entities/general';
import {getCurrentUserId} from '@orlu/redux/selectors/entities/users';
import type {ActionFuncAsync, ActionResult, GetStateFunc} from '@orlu/redux/types/actions';

type BlockScope = NonNullable<UserBlockState['scope']>;
type BlockResult = ActionResult<boolean>;

type PendingRefresh = {
    scope: BlockScope;
    token: string;
    dirty: boolean;
    promise: Promise<BlockResult>;
};

const pendingRefreshes = new WeakMap<GetStateFunc, PendingRefresh>();

// The reducer keeps this same scope object until the signed-in account changes.
function scopeIsCurrent(state: GlobalState, scope: BlockScope, token: string) {
    return state.entities.preferences.userBlocks?.scope === scope &&
        getCurrentUserId(state) === scope.userId &&
        Client4.getUrl() === scope.serverUrl &&
        Client4.getToken() === token;
}

export function refreshUserBlocks(force = false): ActionFuncAsync<boolean> {
    return (dispatch, getState) => {
        const state = getState();
        const userId = getCurrentUserId(state);
        if (!userId || (!force && getConfig(state)?.EnableBasicSafety === undefined)) {
            return Promise.resolve({data: false});
        }

        const serverUrl = Client4.getUrl();
        const token = Client4.getToken();
        let scope = state.entities.preferences?.userBlocks?.scope;
        if (!scope || scope.userId !== userId || scope.serverUrl !== serverUrl) {
            scope = {userId, serverUrl};
            dispatch({type: PreferenceTypes.SET_USER_BLOCK_SCOPE, data: scope});
        }
        const currentScope = scope;
        dispatch({type: PreferenceTypes.INVALIDATE_USER_BLOCK_SNAPSHOT});

        const pending = pendingRefreshes.get(getState);
        if (pending && pending.scope === currentScope && pending.token === token) {
            pending.dirty = true;
            return pending.promise;
        }

        const request: PendingRefresh = {
            scope: currentScope,
            token,
            dirty: false,
            promise: Promise.resolve({data: false}),
        };
        request.promise = (async (): Promise<BlockResult> => {
            do {
                request.dirty = false;
                try {
                    // Each invalidation waits for the current request before reading primary again.
                    // eslint-disable-next-line no-await-in-loop
                    const snapshot = await Client4.getMyUserBlocks();
                    if (!scopeIsCurrent(getState(), currentScope, token)) {
                        return {data: false};
                    }
                    if (!request.dirty) {
                        dispatch({type: PreferenceTypes.RECEIVE_USER_BLOCK_SNAPSHOT, data: snapshot.user_ids});
                        return {data: true};
                    }
                } catch (error) {
                    if (!scopeIsCurrent(getState(), currentScope, token)) {
                        return {data: false};
                    }
                    if (!request.dirty) {
                        dispatch({type: PreferenceTypes.USER_BLOCK_SNAPSHOT_FAILED});
                        return {error: error as ServerError};
                    }
                }
            } while (request.dirty);
            return {data: false};
        })().finally(() => {
            if (pendingRefreshes.get(getState) === request) {
                pendingRefreshes.delete(getState);
            }
        });
        pendingRefreshes.set(getState, request);
        return request.promise;
    };
}

export function updateUserBlock(userId: string, blocked: boolean): ActionFuncAsync<boolean> {
    return async (dispatch, getState) => {
        const currentUserId = getCurrentUserId(getState());
        const scope = getState().entities.preferences.userBlocks?.scope;
        const serverUrl = Client4.getUrl();
        const token = Client4.getToken();
        try {
            await Client4.setUserBlock(userId, blocked);
        } catch (error) {
            return {error: error as ServerError};
        }
        if (getCurrentUserId(getState()) !== currentUserId ||
            Client4.getUrl() !== serverUrl || Client4.getToken() !== token ||
            (scope && !scopeIsCurrent(getState(), scope, token))) {
            return {data: false};
        }

        const snapshot = await dispatch(refreshUserBlocks(true));
        return {data: true, error: snapshot.error};
    };
}
