// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import type {HTMLAttributes} from 'react';

import type {Channel} from '@mattermost/types/channels';

import {getChannelIconClassName} from 'utils/channel_utils';

type Props = {
    channel?: Channel;
} & HTMLAttributes<HTMLElement>;

/** Renders a channel icon as a font glyph (`<i className="icon icon-…"/>`). */
const ChannelTypeIcon = ({channel, className, ...rest}: Props) => {
    const iconClassName = getChannelIconClassName(channel);
    return (
        <i
            className={`icon ${iconClassName}${className ? ` ${className}` : ''}`}
            {...rest}
        />
    );
};

export default ChannelTypeIcon;
