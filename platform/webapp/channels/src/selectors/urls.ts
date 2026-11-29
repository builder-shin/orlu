// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {Channel} from '@orlu/types/channels';
import type {Post} from '@orlu/types/posts';
import type {Team} from '@orlu/types/teams';

import {getRedirectChannelNameForTeam} from '@orlu/redux/selectors/entities/channels';
import {
    getCurrentRelativeTeamUrl,
    getCurrentTeam,
    getCurrentTeamId,
    getTeam,
} from '@orlu/redux/selectors/entities/teams';

import Constants from 'utils/constants';

import type {GlobalState} from 'types/store';

function getTeamRelativeUrl(team: Team | undefined) {
    if (!team) {
        return '';
    }

    return '/' + team.name;
}

export function getPermalinkURL(state: GlobalState, teamId: Team['id'], postId: Post['id']): string {
    let team = getTeam(state, teamId);
    if (!team) {
        team = getCurrentTeam(state);
    }
    return `${getTeamRelativeUrl(team)}/pl/${postId}`;
}

export function getChannelURL(state: GlobalState, channel: Pick<Channel, 'type' | 'name' | 'team_id'>, teamId: string): string {
    let notificationURL;
    if (channel && (channel.type === Constants.DM_CHANNEL || channel.type === Constants.GM_CHANNEL)) {
        // A team DM/GM only resolves in its own team; a teamless (bot) one opens in the current team.
        const team = channel.team_id ? getTeam(state, channel.team_id) : undefined;
        notificationURL = (team ? getTeamRelativeUrl(team) : getCurrentRelativeTeamUrl(state)) + '/channels/' + channel.name;
    } else if (channel) {
        const team = getTeam(state, teamId);
        notificationURL = getTeamRelativeUrl(team) + '/channels/' + channel.name;
    } else if (teamId) {
        const team = getTeam(state, teamId);
        const redirectChannel = getRedirectChannelNameForTeam(state, teamId);
        notificationURL = getTeamRelativeUrl(team) + `/channels/${redirectChannel}`;
    } else {
        const currentTeamId = getCurrentTeamId(state);
        const redirectChannel = getRedirectChannelNameForTeam(state, currentTeamId);
        notificationURL = getCurrentRelativeTeamUrl(state) + `/channels/${redirectChannel}`;
    }
    return notificationURL;
}
