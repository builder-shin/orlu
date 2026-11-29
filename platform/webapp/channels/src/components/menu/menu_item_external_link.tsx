// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {OpenInNewIcon} from '@orlu/compass-icons/components';

import ExternalLink from 'components/external_link';

import type {Props as MenuItemProps} from './menu_item';
import {MenuItem} from './menu_item';

type Props = Omit<MenuItemProps, 'onClick' | 'href'> & {
    href: string;
    showOpenInNewIcon?: boolean;
};

export function MenuItemExternalLink({
    href,
    showOpenInNewIcon = false,
    trailingElements,
    ...otherProps
}: Props) {
    const openInNewIcon = showOpenInNewIcon ? (
        <OpenInNewIcon
            size={16}
            aria-hidden={true}
        />
    ) : undefined;

    return (
        <MenuItem
            {...otherProps}
            component={ExternalLink}
            href={href}
            trailingElements={trailingElements ?? openInNewIcon}
        />
    );
}
