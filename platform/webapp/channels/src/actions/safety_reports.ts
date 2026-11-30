// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {ServerError} from '@orlu/types/errors';
import type {SafetyReportInput, SafetyReviewInput} from '@orlu/types/safety';

import {Client4} from '@orlu/redux/client';
import {isBasicSafetyEnabled} from '@orlu/redux/selectors/entities/user_blocks';
import {isCurrentUserSystemAdmin} from '@orlu/redux/selectors/entities/users';

import type {ActionFuncAsync} from 'types/store';

function safetyRequest<Data>(request: () => Promise<Data>, review = false): ActionFuncAsync<Data> {
    return async (_dispatch, getState) => {
        if (review && (!isBasicSafetyEnabled(getState()) || !isCurrentUserSystemAdmin(getState()))) {
            return {error: {server_error_id: 'app.safety.report.forbidden'}};
        }
        try {
            return {data: await request()};
        } catch (error) {
            return {error: error as ServerError};
        }
    };
}

export const createSafetyReport = (input: SafetyReportInput) => safetyRequest(() => Client4.createSafetyReport(input));
export const getMySafetyReports = (page: number, pageSize: number) => safetyRequest(() => Client4.getMySafetyReports(page, pageSize));
export const getSafetyReportsForReview = (page: number, pageSize: number) => safetyRequest(() => Client4.getSafetyReportsForReview(page, pageSize), true);
export const getSafetyReportForReview = (reportId: string) => safetyRequest(() => Client4.getSafetyReportForReview(reportId), true);
export const reviewSafetyReport = (reportId: string, input: SafetyReviewInput) => safetyRequest(() => Client4.reviewSafetyReport(reportId, input), true);
export const getSafetyReportFile = (reportId: string, fileId: string) => safetyRequest(() => Client4.getSafetyReportFile(reportId, fileId), true);
