// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import {useIntl} from 'react-intl';

export default function MattermostLogo(props: React.HTMLAttributes<HTMLSpanElement>) {
    const {formatMessage} = useIntl();
    return (
        <span {...props}>
            <svg
                version='1.1'
                x='0px'
                y='0px'
                viewBox='0 0 500 500'
                enableBackground='new 0 0 500 500'
                role='img'
                aria-label={formatMessage({id: 'generic_icons.mattermost', defaultMessage: 'orlu Logo'})}
            >
                <text
                    x='250'
                    y='250'
                    textAnchor='middle'
                    dominantBaseline='central'
                    fontFamily='Metropolis, sans-serif'
                    fontSize='190'
                    fontWeight='700'
                >
                    {'orlu'}
                </text>
            </svg>
        </span>
    );
}
