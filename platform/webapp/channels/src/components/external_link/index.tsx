// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

/* eslint-disable @orlu/use-external-link */

import React, {forwardRef} from 'react';

type Props = React.AnchorHTMLAttributes<HTMLAnchorElement> & {
    href: string;
    target?: string;
    rel?: string;
    onClick?: (event: React.MouseEvent<HTMLElement>) => void;
    children: React.ReactNode;
};

const ExternalLink = forwardRef<HTMLAnchorElement, Props>((props, ref) => {
    const handleClick = (e: React.MouseEvent<HTMLElement>) => {
        if (typeof props.onClick === 'function') {
            props.onClick(e);
        }
    };

    return (
        <a
            {...props}
            ref={ref}
            target={props.target || '_blank'}
            rel={props.rel || 'noopener noreferrer'}
            onClick={handleClick}
        >
            {props.children}
        </a>
    );
});

export default ExternalLink;
