// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

export type SafetyReportReason = 'harassment' | 'hate' | 'sexual_exploitation' | 'illegal' | 'rights' | 'other';

export type SafetyReportInput = {
    post_id: string;
    reason: SafetyReportReason;
    comment?: string;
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
