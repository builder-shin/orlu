// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {Client4} from '@orlu/redux/client';

import {renderWithContext, screen, userEvent} from 'tests/react_testing_utils';

import SafetyReportModal from './safety_report_modal';

test('preserves the report through a failed request and shows a confirmed receipt on retry', async () => {
    const report = jest.spyOn(Client4, 'createSafetyReport').
        mockRejectedValueOnce({server_error_id: 'app.safety.report.limit'}).
        mockResolvedValueOnce({
            id: 'receipt-id',
            reason: 'hate',
            status: 'reviewing',
            outcome: 'none',
            create_at: 1700000000000,
            first_response_at: 1700000010000,
            closed_at: 0,
        });

    try {
        renderWithContext(
            <SafetyReportModal
                postId='post-id'
                onExited={jest.fn()}
            />,
        );

        await userEvent.selectOptions(screen.getByLabelText('Reason'), 'hate');
        await userEvent.type(screen.getByLabelText('Additional details (optional)'), 'Retain this comment');
        await userEvent.click(screen.getByRole('button', {name: 'Submit report'}));

        expect(await screen.findByRole('alert')).toHaveTextContent(/try again/i);
        expect(screen.queryByText('receipt-id')).not.toBeInTheDocument();
        expect(screen.getByLabelText('Additional details (optional)')).toHaveValue('Retain this comment');

        await userEvent.click(screen.getByRole('button', {name: 'Submit report'}));
        expect(await screen.findByText('receipt-id')).toBeVisible();
        expect(screen.getByText('Under review')).toBeVisible();
        expect(report).toHaveBeenNthCalledWith(2, {post_id: 'post-id', reason: 'hate', comment: 'Retain this comment'});
    } finally {
        report.mockRestore();
    }
});
