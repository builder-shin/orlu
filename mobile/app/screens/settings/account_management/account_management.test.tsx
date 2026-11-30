// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import {Alert} from 'react-native';

import {submitAccountDeletion} from '@actions/remote/account_deletion';
import NetworkManager from '@managers/network_manager';
import {act, fireEvent, renderWithIntlAndTheme, waitFor} from '@test/intl-test-helper';
import TestHelper from '@test/test_helper';

import AccountManagement from './account_management';

jest.mock('@managers/network_manager');
jest.mock('@actions/remote/account_deletion');

const team = TestHelper.fakeTeamModel({displayName: 'Design'});
const eligibility = jest.fn();
const me = jest.fn();

beforeEach(() => {
    jest.clearAllMocks();
    jest.mocked(NetworkManager.getClient).mockReturnValue({getMe: me, getAccountDeletionEligibility: eligibility} as never);
    me.mockResolvedValue({id: 'member', mfa_active: true});
});

it('keeps organization exit available when the deletion server is unsupported', async () => {
    eligibility.mockRejectedValue(new Error('unsupported'));
    const screen = renderWithIntlAndTheme(
        <AccountManagement
            team={team}
            userId='member'
        />,
    );
    await screen.findByText('Account deletion is unavailable on this server.');
    expect(screen.getByTestId('account_management.leave')).toBeVisible();
    expect(screen.queryByTestId('account_management.delete')).toBeNull();
});

it('explains administrator handoff without offering reauthentication', async () => {
    eligibility.mockResolvedValue({enabled: true, can_delete: false, blockers: ['last_team_admin']});
    const screen = renderWithIntlAndTheme(
        <AccountManagement
            team={team}
            userId='member'
        />,
    );
    await screen.findByText(/Assign another administrator in each organization/);
    expect(screen.queryByTestId('account_management.password')).toBeNull();
});

it.each(['rejected', 'previousAccount'] as const)('requires MFA and shows the %s result after confirmation', async (result) => {
    eligibility.mockResolvedValue({enabled: true, can_delete: true, blockers: []});
    const alert = jest.spyOn(Alert, 'alert');
    jest.mocked(submitAccountDeletion).mockResolvedValue(result);
    const screen = renderWithIntlAndTheme(
        <AccountManagement
            team={team}
            userId='member'
        />,
    );
    fireEvent.press(await screen.findByTestId('account_management.delete'));
    fireEvent.changeText(screen.getByTestId('account_management.password'), 'sample');
    expect(screen.getByTestId('account_management.delete')).toBeDisabled();
    fireEvent.changeText(screen.getByTestId('account_management.mfa'), '000000');
    fireEvent.press(screen.getByTestId('account_management.delete'));
    expect(submitAccountDeletion).not.toHaveBeenCalled();
    const buttons = alert.mock.calls[alert.mock.calls.length - 1]?.[2];
    expect(buttons?.[1].style).toBe('destructive');
    act(() => {
        buttons?.[1].onPress?.();
        buttons?.[1].onPress?.();
    });
    const message = result === 'previousAccount' ? /Could not verify the selected server and account/ : /The server declined the request/;
    await waitFor(() => expect(screen.getByText(message)).toBeVisible());
    expect(submitAccountDeletion).toHaveBeenCalledTimes(1);
    expect(screen.getByTestId('account_management.password').props.value).toBe('');
});
