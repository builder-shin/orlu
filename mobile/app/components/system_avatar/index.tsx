// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import ExpoImage from '@components/expo_image';
import {View as ViewConstants} from '@constants';

const logo = require('@assets/images/icon.png');

const style = {
    width: ViewConstants.PROFILE_PICTURE_SIZE,
    height: ViewConstants.PROFILE_PICTURE_SIZE,
    borderRadius: ViewConstants.PROFILE_PICTURE_SIZE / 2,
};

const SystemAvatar = () => {
    return (
        <ExpoImage
            cachePolicy='memory'
            source={logo}
            style={style}
            testID='system_avatar'
        />
    );
};

export default SystemAvatar;
