// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import type {SafetyReportRecord} from '@orlu/types/safety';

import {Client4} from '@orlu/redux/client';

import {renderWithContext, screen, userEvent} from 'tests/react_testing_utils';
import {TestHelper} from 'utils/test_helper';

import SafetyReports, {ReportList} from './safety_reports';

const pending: SafetyReportRecord = {
    id: 'report-id',
    post_id: 'reported-post-id',
    reporter_id: 'reporter-id',
    target_id: 'target-id',
    reported_update_at: 1700000000000,
    reason: 'harassment',
    status: 'pending',
    outcome: 'none',
    create_at: 1700000001000,
    first_response_at: 0,
    closed_at: 0,
};

function state(roles: string) {
    const user = TestHelper.getUserMock({id: 'active-user', roles});
    return {
        entities: {
            general: {config: {EnableBasicSafety: 'true'}},
            users: {currentUserId: user.id, profiles: {[user.id]: user}},
        },
    };
}

afterEach(() => jest.restoreAllMocks());

test('does not read the operator queue as a delegated user administrator', () => {
    const list = jest.spyOn(Client4, 'getSafetyReportsForReview');
    renderWithContext(<SafetyReports/>, state('system_user system_user_manager'));
    expect(screen.queryByRole('heading', {name: 'Safety reports'})).not.toBeInTheDocument();
    expect(list).not.toHaveBeenCalled();
});

test('the personal list uses the own projection even for a system admin', async () => {
    const own = jest.spyOn(Client4, 'getMySafetyReports').mockResolvedValue([pending]);
    const review = jest.spyOn(Client4, 'getSafetyReportsForReview');
    renderWithContext(<ReportList/>, state('system_user system_admin'));
    expect(await screen.findByText('report-id')).toBeVisible();
    expect(screen.getByText('Awaiting staff response')).toBeVisible();
    expect(own).toHaveBeenCalledWith(0, 20);
    expect(review).not.toHaveBeenCalled();
    expect(screen.queryByText('reporter-id')).not.toBeInTheDocument();
});

test.each([
    ['review', 'Under review', 'none', 'current'],
    ['hide_post', 'Message hidden', 'content_hidden', 'deleted'],
    ['suspend_user', 'Account suspended', 'account_suspended', 'edited'],
] as const)('reviews the single report and displays the server outcome for %s', async (action, outcomeLabel, outcome, sourceState) => {
    const finalized = {
        ...pending,
        first_response_at: 1700000002000,
        status: action === 'review' ? 'reviewing' as const : 'closed' as const,
        outcome,
        result: 'Public answer',
        closed_at: action === 'review' ? 0 : 1700000002000,
    };
    jest.spyOn(Client4, 'getSafetyReportsForReview').mockResolvedValueOnce([pending]).mockResolvedValue([finalized]);
    const getDetail = jest.spyOn(Client4, 'getSafetyReportForReview').
        mockResolvedValueOnce({...pending, source: {state: sourceState, message: sourceState === 'deleted' ? '' : 'Only the reported post'}}).
        mockResolvedValue({...finalized, source: {state: sourceState}});
    const save = jest.spyOn(Client4, 'reviewSafetyReport').mockResolvedValue(finalized);

    renderWithContext(<SafetyReports/>, state('system_user system_admin'));
    await userEvent.click(await screen.findByRole('button', {name: /Harassment/}));
    await userEvent.selectOptions(await screen.findByLabelText('Review action'), action);
    await userEvent.type(screen.getByLabelText(/Response visible/), 'Public answer');
    await userEvent.click(screen.getByRole('button', {name: 'Apply action'}));
    expect(await screen.findByText('Public answer')).toBeVisible();
    expect(screen.getAllByText(outcomeLabel, {exact: false}).length).toBeGreaterThan(0);
    expect(save).toHaveBeenCalledWith(pending.id, {action, result: 'Public answer'});
    expect(getDetail).toHaveBeenCalledWith(pending.id);
    expect(screen.queryByRole('link')).not.toBeInTheDocument();
});
