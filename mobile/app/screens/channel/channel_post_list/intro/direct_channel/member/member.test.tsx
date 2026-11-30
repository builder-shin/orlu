// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {renderWithIntlAndTheme} from '@test/intl-test-helper';
import TestHelper from '@test/test_helper';

import Member from './member';

it('removes the avatar when the DM peer profile disappears before its membership', () => {
    const user = TestHelper.fakeUserModel({id: 'peer'});
    const view = renderWithIntlAndTheme(
        <Member
            channelId='dm'
            user={user}
        />,
    );
    expect(view.getByTestId('channel_intro.peer.profile_picture')).toBeVisible();
    view.rerender(<Member channelId='dm'/>);
    expect(view.queryByTestId('channel_intro.peer.profile_picture')).toBeNull();
});
