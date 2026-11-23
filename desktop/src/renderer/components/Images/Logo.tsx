// Copyright (c) 2016-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

type Props = {
    width?: number;
    height?: number;
}

export default ({
    width = 170,
    height = 28,
}: Props) => (
    <svg
        width={width}
        height={height}
        viewBox='0 0 170 28'
        fill='none'
        xmlns='http://www.w3.org/2000/svg'
        role='img'
        aria-label='orlu'
    >
        <text
            x='0'
            y='23'
            fill='var(--center-channel-color)'
            fontFamily='inherit'
            fontSize='28'
            fontWeight='700'
        >
            {'orlu'}
        </text>
    </svg>
);
