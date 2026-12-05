// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {createSelector} from '@orlu/redux/selectors/create_selector';
import {getConfig} from '@orlu/redux/selectors/entities/general';

import type {GlobalState} from 'types/store';

export const getHuddleForChannel = (state: GlobalState, channelId: string) => state.views.huddles.byChannel[channelId];

const getParticipantMap = (state: GlobalState, huddleId: string) => state.views.huddles.participants[huddleId];

export const getHuddleParticipants = createSelector(
    'getHuddleParticipants',
    getParticipantMap,
    (map) => Object.values(map || {}).sort((a, b) => a.join_at - b.join_at),
);

export const getMyHuddle = (state: GlobalState) => state.views.huddles.mine;

export const isHuddlesEnabled = (state: GlobalState) => getConfig(state).EnableHuddles === 'true';
