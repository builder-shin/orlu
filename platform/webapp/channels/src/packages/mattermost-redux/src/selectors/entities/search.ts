// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {GlobalState} from '@orlu/types/store';

import {createSelector} from '@orlu/redux/selectors/create_selector';
import {getMyGroupMentionKeys} from '@orlu/redux/selectors/entities/groups';
import {getCurrentTeamId} from '@orlu/redux/selectors/entities/teams';
import {getCurrentUserMentionKeys} from '@orlu/redux/selectors/entities/users';
import type {UserMentionKey} from '@orlu/redux/selectors/entities/users';

export const getCurrentSearchForCurrentTeam: (state: GlobalState) => string = createSelector(
    'getCurrentSearchForCurrentTeam',
    (state: GlobalState) => state.entities.search.current,
    getCurrentTeamId,
    (current, teamId) => {
        return current[teamId];
    },
);

export const getAllUserMentionKeys: (state: GlobalState) => UserMentionKey[] = createSelector(
    'getAllUserMentionKeys',
    getCurrentUserMentionKeys,
    (state: GlobalState) => getMyGroupMentionKeys(state, false),
    (userMentionKeys, groupMentionKeys) => {
        return userMentionKeys.concat(groupMentionKeys);
    },
);

export const getSearchTruncationInfo = (state: GlobalState) => {
    return state.entities.search.truncationInfo;
};

export const isSearchTruncated = (state: GlobalState, searchType: 'posts' | 'files'): boolean => {
    const truncationInfo = getSearchTruncationInfo(state);
    return Boolean(truncationInfo && truncationInfo[searchType] > 0);
};
