// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import type IconProps from '@mattermost/compass-icons/components/props';
import type {Channel} from '@mattermost/types/channels';

import {getChannelIconComponent} from 'utils/channel_utils';

type Props = {
    channel?: Channel;
    'data-testid'?: string;
} & Partial<IconProps>;

/**
 * Renders the SVG icon for a channel: archive icon for archived channels, lock icon for private
 * channels, globe icon for everything else.
 *
 * `size`, `className`, and `data-testid` are forwarded to the rendered SVG component.
 */
export default function ChannelIcon({channel, size, className, 'data-testid': testId, ...rest}: Props) {
    const IconComponent = getChannelIconComponent(channel);

    return (
        <IconComponent
            size={size}
            className={className}
            {...(testId !== undefined && {'data-testid': testId})}
            {...rest}
        />
    );
}
