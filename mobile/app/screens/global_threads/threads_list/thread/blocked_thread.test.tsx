// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {fireEvent} from '@testing-library/react-native';
import React from 'react';

import {fetchAndSwitchToThread} from '@actions/remote/thread';
import {useUserBlocks} from '@hooks/user_blocks';
import {renderWithIntlAndTheme} from '@test/intl-test-helper';

import {ProtectedThread} from './thread';

jest.mock('@hooks/user_blocks');
jest.mock('@actions/remote/thread');

it('opens replies without revealing the blocked root or its author', () => {
    jest.mocked(useUserBlocks).mockReturnValue({status: 'ready', owner: 'reader', ids: ['blocked'], enabled: true});
    const props = {post: {id: 'root', userId: 'blocked', message: 'hidden source'}, thread: {id: 'root', replyCount: 2}, channel: {id: 'public'}} as never;
    const view = renderWithIntlAndTheme(<ProtectedThread {...props as React.ComponentProps<typeof ProtectedThread>}/>);
    expect(view.queryByText('hidden source')).toBeNull();
    fireEvent.press(view.getByText('2 replies'));
    expect(fetchAndSwitchToThread).toHaveBeenCalledWith(expect.any(String), 'root');
    expect(view.queryByText('hidden source')).toBeNull();
});
