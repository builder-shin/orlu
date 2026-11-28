// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {Database, Q} from '@nozbe/watermelondb';
import {of as of$} from 'rxjs';

import {MM_TABLES} from '@constants/database';
import {filterDMsInOtherTeams} from '@utils/categories';

import type ChannelModel from '@typings/database/models/servers/channel';
import type MyChannelModel from '@typings/database/models/servers/my_channel';

const {SERVER: {CHANNEL, MY_CHANNEL}} = MM_TABLES;

export const retrieveChannels = (database: Database, myChannels: MyChannelModel[], orderedByLastViewedAt = false) => {
    const ids = myChannels.map((m) => m.id);
    if (ids.length) {
        const idsStr = `'${ids.join("','")}'`;
        const order = orderedByLastViewedAt ? 'order by my.last_viewed_at desc' : '';
        return database.get<ChannelModel>(CHANNEL).query(
            Q.unsafeSqlQuery(`select distinct c.* from ${MY_CHANNEL} my
            inner join ${CHANNEL} c on c.id=my.id and c.id in (${idsStr})
            ${order}`),
        ).observe();
    }

    return of$([]);
};

// orlu: 다른 팀의 DM/GM도 team_id가 있으므로, 보관된 팀 채널과 함께 현재 팀이 아닌 개인 메시지를 뺀다.
export const removeChannelsFromArchivedTeams = (recentChannels: ChannelModel[], teamIds: Set<string>, currentTeamId: string) => {
    return filterDMsInOtherTeams(recentChannels, currentTeamId).filter((channel) => {
        if (!channel.teamId) {
            return true;
        }
        return teamIds.has(channel.teamId);
    });
};
