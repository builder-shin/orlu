// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {safetySession} from '@actions/remote/user_blocks';
import {getCurrentUserId} from '@queries/servers/system';
import {renderWithIntlAndTheme} from '@test/intl-test-helper';

import SafetyReports from './index';

jest.mock('@actions/remote/user_blocks');
jest.mock('@queries/servers/system');

it('distinguishes receipt from the first human response and closed result without reading the source', async () => {
    const row = {reason: 'other', create_at: 1000, first_response_at: 0, closed_at: 0};
    const getOwnSafetyReports = jest.fn().mockResolvedValue([
        {...row, id: 'report1', status: 'pending', outcome: 'none'},
        {...row, id: 'report2', status: 'closed', first_response_at: 2000, closed_at: 3000, outcome: 'content_hidden', result: 'Reviewed'},
    ]);
    jest.mocked(safetySession).mockReturnValue({database: {}, current: () => true, client: {getOwnSafetyReports}} as never);
    jest.mocked(getCurrentUserId).mockResolvedValue('actor');
    const view = renderWithIntlAndTheme(<SafetyReports owner='actor'/>);
    expect(await view.findByText('Awaiting the reviewer’s first response')).toBeTruthy();
    expect(view.getAllByText(/Received on/)).toHaveLength(2);
    expect(view.getAllByText(/First reviewer response on/)).toHaveLength(1);
    expect(view.getByText('Message hidden')).toBeTruthy();
    expect(view.getByText('Reviewed')).toBeTruthy();
    expect(getOwnSafetyReports).toHaveBeenCalledWith(0);
});
