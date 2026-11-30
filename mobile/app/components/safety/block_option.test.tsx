// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {act, fireEvent} from '@testing-library/react-native';
import React from 'react';
import {Alert} from 'react-native';

import {changeUserBlock, safetySession} from '@actions/remote/user_blocks';
import {useUserBlocks} from '@hooks/user_blocks';
import {renderWithIntlAndTheme} from '@test/intl-test-helper';

import BlockOption from './block_option';

jest.mock('@actions/remote/user_blocks');
jest.mock('@hooks/user_blocks');

afterEach(() => jest.restoreAllMocks());

it.each([false, true])('confirms the effect before changing one direction, including removal while disabled: %s', async (removing) => {
    jest.mocked(useUserBlocks).mockReturnValue({status: 'ready', owner: 'actor', ids: removing ? ['peer'] : [], enabled: !removing});
    jest.mocked(safetySession).mockReturnValue({current: () => true} as never);
    jest.mocked(changeUserBlock).mockResolvedValueOnce(false);
    const alert = jest.spyOn(Alert, 'alert').mockImplementation(() => {});
    const view = renderWithIntlAndTheme(<BlockOption target='peer'/>);
    const label = removing ? 'Unblock' : 'Block user';
    fireEvent.press(view.getByText(label));
    expect(alert.mock.calls[0][1]).toContain(removing ? 'Their own block' : 'New direct messages');
    expect(changeUserBlock).not.toHaveBeenCalled();
    const confirm = alert.mock.calls[0][2]?.find((button) => button.style === 'destructive')?.onPress;
    await act(async () => {
        await Promise.all([confirm?.(), confirm?.()]);
    });
    expect(changeUserBlock).toHaveBeenCalledTimes(1);
    expect(changeUserBlock).toHaveBeenCalledWith(expect.any(String), 'actor', 'peer', !removing);
    expect(alert.mock.calls[1][0]).toContain('Your change was saved');
    jest.mocked(changeUserBlock).mockClear();
});
