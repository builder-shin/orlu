// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {channelBannerEnabled} from '@orlu/types/channels';
import type {GlobalState} from '@orlu/types/store';

import {General} from '@orlu/redux/constants';
import {getChannel, getChannelBanner} from '@orlu/redux/selectors/entities/channels';

export const selectShowChannelBanner = (state: GlobalState, channelId: string): boolean => {
    const channelBannerInfo = getChannelBanner(state, channelId);
    const channel = getChannel(state, channelId);
    const isValidChannelType = Boolean(channel && (channel.type === General.OPEN_CHANNEL || channel.type === General.PRIVATE_CHANNEL));
    return isValidChannelType && channelBannerEnabled(channelBannerInfo);
};
