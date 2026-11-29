// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {Channel} from '@orlu/types/channels';

import {fetchMissingChannels} from '@orlu/redux/actions/channels';
import {getChannel} from '@orlu/redux/selectors/entities/channels';

import {makeUseEntity} from 'components/common/hooks/useEntity';

export const useChannel = makeUseEntity<Channel>({
    name: 'useChannel',
    fetch: (channelId: string) => fetchMissingChannels([channelId]),
    selector: getChannel,
});
