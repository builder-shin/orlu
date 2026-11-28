// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {GlobalState} from 'types/store';

import {getChannelURL} from './urls';

describe('selectors/urls getChannelURL', () => {
    const state = {
        entities: {
            teams: {
                currentTeamId: 'teamB',
                teams: {
                    teamA: {id: 'teamA', name: 'team-a'},
                    teamB: {id: 'teamB', name: 'team-b'},
                },
            },
        },
    } as unknown as GlobalState;

    test('uses the DM team, not the current team', () => {
        expect(getChannelURL(state, {type: 'D', name: 'u1__u2', team_id: 'teamA'}, '')).toBe('/team-a/channels/u1__u2');
    });

    test('uses the GM team, not the current team', () => {
        expect(getChannelURL(state, {type: 'G', name: 'gm', team_id: 'teamA'}, 'teamB')).toBe('/team-a/channels/gm');
    });

    test('falls back to the current team for a teamless DM', () => {
        expect(getChannelURL(state, {type: 'D', name: 'u1__bot', team_id: ''}, 'teamA')).toBe('/team-b/channels/u1__bot');
    });
});
