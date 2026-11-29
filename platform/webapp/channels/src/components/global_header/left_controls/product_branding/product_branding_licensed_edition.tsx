// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {type JSX} from 'react';

import {ProductChannelsIcon} from '@mattermost/compass-icons/components';

const ProductBranding = (): JSX.Element => {
    return (
        <span className='globalHeader-leftControls-productBranding-licensedEdition'>
            <ProductChannelsIcon size={24}/>
            <span className='globalHeader-leftControls-productBranding-licensedEdition-heading'>
                {'Channels'}
            </span>
        </span >
    );
};

export default ProductBranding;
