// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {type JSX} from 'react';

import GlobalSearchNav from './global_search_nav/global_search_nav';
import UserGuideDropdown from './user_guide_dropdown';

import './center_control.scss';

const CenterControls = (): JSX.Element => {
    return (
        <div className='globalHeader-centerControls'>
            <GlobalSearchNav/>
            <UserGuideDropdown/>
        </div>
    );
};

export default CenterControls;
