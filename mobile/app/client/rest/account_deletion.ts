// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import GenericClient from '@orlu/react-native-network-client';

export type DeletionStatus = {
    status: 'pending' | 'processing' | 'retrying' | 'completed';
    requested_at: number;
    completed_at?: number;
    expires_at?: number;
};

export type DeletionEligibility = {enabled: boolean; can_delete: boolean; blockers: string[]};

const isStatus = (status: unknown): status is DeletionStatus['status'] =>
    status === 'pending' || status === 'processing' || status === 'retrying' || status === 'completed';

// Keep the original credential snapshot for admission. Anonymous lookup never borrows a session.
// The pinned native transport disables cookies, redirects and caching for these secret-bearing bodies.
export async function getIsolatedAccountId(url: string, headers: Record<string, string>): Promise<string | undefined> {
    const response = await GenericClient.get(url, {
        isolated: true, timeoutInterval: 15000, headers: {...headers, 'Cache-Control': 'no-store'},
    });
    return response.code === 200 && typeof response.data?.id === 'string' ? response.data.id : undefined;
}

export async function fetchDeletionStatus(url: string, body: Record<string, string>, headers?: Record<string, string>): Promise<DeletionStatus> {
    const response = await GenericClient.post(url, {
        isolated: true,
        timeoutInterval: 15000,
        headers: {...headers, 'Content-Type': 'application/json', 'Cache-Control': 'no-store'},
        body,
    });
    const result = response.data;
    if (response.code !== (headers ? 202 : 200)) {
        const rejected = response.code === 401 && [
            'api.user.check_user_password.invalid.app_error',
            'api.user.check_user_mfa.bad_code.app_error',
            'api.user.check_user_login_attempts.too_many.app_error',
        ].some((id) => id === result?.id);
        throw Object.assign(new Error('Deletion request failed'), {status_code: response.code, rejected});
    }
    if (!isStatus(result?.status) || typeof result.requested_at !== 'number' || result.requested_at <= 0) {
        throw new Error('Unknown deletion status');
    }
    if (result.status === 'completed') {
        const {completed_at, expires_at} = result;
        if (typeof completed_at !== 'number' || typeof expires_at !== 'number' || !(completed_at > 0 && expires_at > completed_at)) {
            throw new Error('Unknown deletion expiry');
        }
        return {status: result.status, requested_at: result.requested_at, completed_at, expires_at};
    }
    return {status: result.status, requested_at: result.requested_at};
}

export const getAnonymousDeletionStatus = (serverUrl: string, receipt: string) => fetchDeletionStatus(
    `${serverUrl}/api/v4/users/deletion/status`, {receipt},
);
