// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import styled from 'styled-components';

import logoMark from 'images/logo_mark.png';

type Props = {
    width?: number;
    height?: number;
    className?: string;
};

const Svg = styled.svg.attrs({
    version: '1.1',
    xmlns: 'http://www.w3.org/2000/svg',
    xmlnsXlink: 'http://www.w3.org/1999/xlink',
})``;

export default (props: Props) => (
    <Svg
        className={props.className}
        width={props.width ? props.width.toString() : '182'}
        height={props.height ? props.height.toString() : '30'}
        viewBox='0 0 182 30'
        fill='none'
        xmlns='http://www.w3.org/2000/svg'
    >
        <image
            href={logoMark}
            width='30'
            height='30'
        />
        <text
            x='38'
            y='24'
            fill='#1E325C'
            fontFamily='Metropolis, sans-serif'
            fontSize='28'
            fontWeight='700'
        >
            {'오를루'}
        </text>
    </Svg>
);
