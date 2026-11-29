// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {type JSX} from 'react';

import {isDesktopApp} from '@mattermost/shared/utils/user_agent';

import HistoryButtons from './history_buttons';
import {ProductHeading} from './product_branding';

import './left_controls.scss';

// orlu: 제품 메뉴(격자 아이콘·제품 이름·에디션 배지)는 보이지 않는다. 관리자는 /admin_console로 바로 들어간다.
const LeftControls = (): JSX.Element => (
    <div className='globalHeader-leftControls'>
        <ProductHeading/>
        {isDesktopApp() && <HistoryButtons/>}
    </div>
);

export default LeftControls;
