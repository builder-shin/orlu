// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {act, fireEvent, waitFor} from '@testing-library/react-native';
import React from 'react';

import {safetySession} from '@actions/remote/user_blocks';
import {getCurrentUserId} from '@queries/servers/system';
import {renderWithIntlAndTheme} from '@test/intl-test-helper';

import ReportPost from './index';

jest.mock('@actions/remote/user_blocks');
jest.mock('@queries/servers/system');

it('retains the reason and comment after rejection and shows the receipt only after server acknowledgement', async () => {
    jest.spyOn(Date, 'now').mockReturnValue(1000);
    const createSafetyReport = jest.
        fn().
        mockRejectedValueOnce({status_code: 429}).
        mockResolvedValueOnce({id: 'report', create_at: 1000});
    jest.mocked(safetySession).mockReturnValue({
        database: {},
        current: () => true,
        client: {createSafetyReport},
    } as never);
    jest.mocked(getCurrentUserId).mockResolvedValue('owner');
    try {
        const view = renderWithIntlAndTheme(
            <ReportPost
                owner='owner'
                postId='target'
            />,
        );
        fireEvent.press(view.getByText('Harassment'));
        fireEvent.changeText(view.getByTestId('safety.comment'), 'details');
        await act(async () => {
            fireEvent.press(view.getByText('Submit report'));
            fireEvent.press(view.getByText('Submit report'));
        });
        expect(createSafetyReport).toHaveBeenCalledTimes(1);
        expect(view.getByDisplayValue('details')).toBeTruthy();
        expect(view.getByText('Too many reports. Try again later.')).toBeTruthy();
        jest.mocked(Date.now).mockReturnValue(3000);
        fireEvent.press(view.getByText('Submit report'));
        await waitFor(() => expect(view.getByText(/Report received/)).toBeTruthy());
        expect(view.getByText('Report ID: report')).toBeTruthy();
        expect(createSafetyReport).toHaveBeenLastCalledWith({
            post_id: 'target',
            reason: 'harassment',
            comment: 'details',
        });
    } finally {
        jest.restoreAllMocks();
    }
});
