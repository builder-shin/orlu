// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import {useIntl} from 'react-intl';
import {useSelector} from 'react-redux';

import {getHuddleForChannel, isHuddlesEnabled} from 'selectors/huddles';

import type {GlobalState} from 'types/store';

import './huddle_bar.scss';

export default function SidebarHuddleIndicator({channelId}: {channelId: string}) {
    const {formatMessage} = useIntl();
    const active = useSelector((state: GlobalState) => isHuddlesEnabled(state) && Boolean(getHuddleForChannel(state, channelId)));
    if (!active) {
        return null;
    }
    return (
        <i
            role='img'
            className='icon icon-headphones SidebarHuddleIndicator'
            aria-label={formatMessage({id: 'huddle.in_progress', defaultMessage: 'Huddle in progress'})}
        />
    );
}
