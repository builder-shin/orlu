// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import {useHistory} from 'react-router-dom';

import {CheckIcon, ProductChannelsIcon} from '@mattermost/compass-icons/components';

import * as Menu from 'components/menu';

export default function ProductChannelsMenuItem(firstMenuItemProps: Menu.FirstMenuItemProps) {
    const history = useHistory();

    function handleClick() {
        history.push('/');
    }

    return (
        <Menu.Item
            className='globalHeader-leftControls-productSwitcherMenu-productMenuItem'
            leadingElement={(
                <ProductChannelsIcon
                    size={24}
                    aria-hidden='true'
                />
            )}
            labels={(
                <span>
                    {'Channels'}
                </span>
            )}
            trailingElements={(
                <CheckIcon
                    size={18}
                    aria-hidden='true'
                />
            )}
            onClick={handleClick}
            {...firstMenuItemProps}
        />
    );
}
