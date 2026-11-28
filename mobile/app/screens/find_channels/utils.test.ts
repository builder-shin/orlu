// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import TestHelper from '@test/test_helper';

import {removeChannelsFromArchivedTeams} from './utils';

describe('removeChannelsFromArchivedTeams', () => {
    const ch = (id: string, type: ChannelType, teamId: string) => TestHelper.fakeChannelModel({id, type, teamId});

    it('drops archived team channels and DMs of other teams, keeping teamless bot DMs', () => {
        const channels = [
            ch('open1', 'O', 'team1'),
            ch('archived', 'O', 'gone'),
            ch('dm1', 'D', 'team1'),
            ch('dm2', 'D', 'team2'),
            ch('gm2', 'G', 'team2'),
            ch('bot', 'D', ''),
        ];
        const result = removeChannelsFromArchivedTeams(channels, new Set(['team1', 'team2']), 'team1');
        expect(result.map((c) => c.id)).toEqual(['open1', 'dm1', 'bot']);
    });
});
