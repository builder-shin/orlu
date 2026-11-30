// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {finishRecoveredDeletion} from '@actions/remote/account_deletion';
import {getAnonymousDeletionStatus} from '@client/rest/account_deletion';
import {getActiveDeletionReceipts} from '@init/deletion_receipts';
import {fireEvent, renderWithIntlAndTheme, waitFor} from '@test/intl-test-helper';

import DeletionStatusScreen from '.';

jest.mock('@actions/remote/account_deletion');
jest.mock('@client/rest/account_deletion');
jest.mock('@init/deletion_receipts');

it('recovers after restart, stays uncertain on 404, and renders only the confirmed server state', async () => {
    jest.mocked(getActiveDeletionReceipts).mockResolvedValue([{serverUrl: 'https://test', userId: 'a', receipt: 'device-secret', requestedAt: 1}]);
    jest.mocked(getAnonymousDeletionStatus).
        mockRejectedValueOnce({status_code: 404}).
        mockResolvedValueOnce({status: 'pending', requested_at: 1}).
        mockResolvedValueOnce({status: 'retrying', requested_at: 1}).
        mockResolvedValueOnce({status: 'completed', requested_at: 1, completed_at: 2, expires_at: 3});
    const screen = renderWithIntlAndTheme(<DeletionStatusScreen/>);
    await screen.findByText(/The server has not confirmed/);

    // Polls are ordered by the authoritative server state.
    /* eslint-disable no-await-in-loop */
    for (const label of ['Deletion in progress', 'Server is retrying deletion', 'Deletion complete']) {
        await waitFor(() => expect(screen.getByTestId('deletion_status.refresh')).toBeEnabled());
        fireEvent.press(screen.getByTestId('deletion_status.refresh'));
        await screen.findByText(label);
    }
    /* eslint-enable no-await-in-loop */
    expect(screen.queryByText('device-secret')).toBeNull();
    expect(screen.getByText('Remove this receipt from device')).toBeVisible();
});

it('separates confirmed server completion from retryable device cleanup after restart', async () => {
    const record = {serverUrl: 'https://test', userId: 'a', receipt: 'device-secret', requestedAt: 1, expiresAt: 100, tokenHash: 'binding', cleanup: 'pending' as const};
    jest.mocked(getActiveDeletionReceipts).mockResolvedValue([record]);
    jest.mocked(getAnonymousDeletionStatus).mockRejectedValue(new Error('offline'));
    jest.mocked(finishRecoveredDeletion).mockRejectedValueOnce(new Error('storage')).mockResolvedValueOnce(true);
    const screen = renderWithIntlAndTheme(<DeletionStatusScreen/>);
    await screen.findByText('Deletion complete');
    await waitFor(() => expect(screen.getByTestId('deletion_status.refresh')).toBeEnabled());
    expect(screen.getByText(/This device still has local data to clear/)).toBeVisible();
    expect(screen.queryByText('Remove this receipt from device')).toBeNull();
    fireEvent.press(screen.getByText('Retry clearing this device'));
    await screen.findByText('Remove this receipt from device');
    expect(screen.queryByText(/This device still has local data to clear/)).toBeNull();
});
