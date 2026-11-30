// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

export type SafetyReportReason = 'harassment' | 'hate' | 'sexual_exploitation' | 'illegal' | 'rights' | 'other';

export type SafetyReportInput = {
    post_id: string;
    reason: SafetyReportReason;
    comment?: string;
};

export type SafetyReviewAction = 'review' | 'hide_post' | 'suspend_user' | 'close_no_action';

export type SafetyReviewInput = {
    action: SafetyReviewAction;
    result?: string;
};

export type SafetyReport = {
    id: string;
    post_id?: string;
    reason: SafetyReportReason;
    comment?: string;
    status: 'pending' | 'reviewing' | 'closed';
    outcome: 'none' | 'no_action' | 'content_hidden' | 'account_suspended';
    result?: string;
    create_at: number;
    first_response_at: number;
    closed_at: number;
};

export type SafetyReportRecord = SafetyReport & {
    reporter_id: string;
    target_id?: string;
    reviewer_id?: string;
    reported_update_at: number;
};

export type SafetyReportDetail = SafetyReportRecord & {
    source: {
        state: 'current' | 'edited' | 'deleted';
        message?: string;
        update_at?: number;
        files?: Array<{id: string; name: string}>;
    };
};

export type UserBlockList = {
    user_ids: string[];
};

export type UserBlockState = {
    scope: {userId: string; serverUrl: string} | null;
    status: 'loading' | 'ready' | 'error';
    userIds: string[];
};
