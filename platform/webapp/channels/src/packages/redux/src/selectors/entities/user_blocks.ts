// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {GlobalState} from '@orlu/types/store';

import {Client4} from '@orlu/redux/client';

import {getConfig} from './general';
import {getCurrentUserId} from './users';

const EMPTY_IDS: readonly string[] = [];

export function isBasicSafetyEnabled(state: GlobalState) {
    return getConfig(state)?.EnableBasicSafety === 'true';
}

function currentBlocks(state: GlobalState) {
    const snapshot = state.entities.preferences?.userBlocks;
    if (snapshot?.scope?.userId === getCurrentUserId(state) && snapshot?.scope?.serverUrl === Client4.getUrl()) {
        return snapshot;
    }
    return undefined;
}

export function getBlockedUserIds(state: GlobalState): readonly string[] {
    return currentBlocks(state)?.userIds ?? EMPTY_IDS;
}

export function getUserBlockSnapshotStatus(state: GlobalState) {
    return currentBlocks(state)?.status ?? 'loading';
}

export function supportsUserBlocks(state: GlobalState) {
    return getConfig(state)?.EnableBasicSafety !== undefined;
}

export function isUserBlocked(state: GlobalState, userId: string) {
    return getBlockedUserIds(state).includes(userId);
}
