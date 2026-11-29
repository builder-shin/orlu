// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {GlobalState} from '@orlu/types/store';
import type {UserProfile, UserProfileWithLastViewAt} from '@orlu/types/users';

import {createSelector} from '@orlu/redux/selectors/create_selector';
import {getMyChannelMemberships, getAllDmChannels} from '@orlu/redux/selectors/entities/channels';
import {getCurrentTeamId} from '@orlu/redux/selectors/entities/teams';
import {getCurrentUserId, getUserStatuses} from '@orlu/redux/selectors/entities/users';
import {getDirectChannelName} from '@orlu/redux/utils/channel_utils';

export function makeAddLastViewAtToProfiles(): (state: GlobalState, profiles: UserProfile[]) => UserProfileWithLastViewAt[] {
    return createSelector(
        'makeAddLastViewAtToProfiles',
        getCurrentUserId,
        getMyChannelMemberships,
        getAllDmChannels,
        getCurrentTeamId,
        getUserStatuses,
        (_: GlobalState, profiles: UserProfile[]) => profiles,
        (currentUserId, memberships, allDmChannels, currentTeamId, userStatuses, profiles) => {
            // 같은 이름의 DM이 팀마다 있을 수 있어 현재 팀(또는 팀 없는) DM만 쓴다.
            const dmChannels = Object.values(allDmChannels).filter((c) => !c.team_id || c.team_id === currentTeamId);
            const formattedProfiles: UserProfileWithLastViewAt[] = profiles.map((profile) => {
                const channelName = getDirectChannelName(currentUserId, profile.id);
                const channel = dmChannels.find((c) => c.name === channelName);
                const membership = channel ? memberships[channel.id] : null;
                const status = userStatuses[profile.id];

                return {
                    ...profile,
                    status,
                    last_viewed_at: channel && membership ? membership.last_viewed_at : 0,
                };
            });

            return formattedProfiles;
        },
    );
}
