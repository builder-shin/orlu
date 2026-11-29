// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {Channel} from '@orlu/types/channels';
import type {Post} from '@orlu/types/posts';
import type {Team} from '@orlu/types/teams';

import type {
    ContentFlaggingChannelRequestIdentifier,
    ContentFlaggingTeamRequestIdentifier,
} from '@orlu/redux/actions/content_flagging';
import {
    loadContentFlaggingTeam,
    loadContentFlaggingChannel,
    loadFlaggedPost,
} from '@orlu/redux/actions/content_flagging';
import {
    getContentFlaggingChannel,
    getContentFlaggingTeam,
    getFlaggedPost,
} from '@orlu/redux/selectors/entities/content_flagging';

import {makeUseEntity} from 'components/common/hooks/useEntity';

export const useGetFlaggedPost = makeUseEntity<Post | undefined>({
    name: 'useGetFlaggedPost',
    fetch: loadFlaggedPost,
    selector: getFlaggedPost,
});

export const useGetContentFlaggingChannel = makeUseEntity<Channel | undefined, ContentFlaggingChannelRequestIdentifier>({
    name: 'useGetContentFlaggingChannel',
    fetch: loadContentFlaggingChannel,
    selector: getContentFlaggingChannel,
});

export const useGetContentFlaggingTeam = makeUseEntity<Team | undefined, ContentFlaggingTeamRequestIdentifier>({
    name: 'useGetContentFlaggingTeam',
    fetch: loadContentFlaggingTeam,
    selector: getContentFlaggingTeam,
});
