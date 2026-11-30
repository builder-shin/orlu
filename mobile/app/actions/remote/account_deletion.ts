// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {getLoginGeneration, isLoginInProgress, withSessionTransition} from '@actions/local/session/transition';
import {getAnonymousDeletionStatus, type DeletionStatus} from '@client/rest/account_deletion';
import {HEADER_BEARER} from '@client/rest/constants';
import DatabaseManager from '@database/manager';
import {getStoredServerToken} from '@init/credentials';
import {deletionTokenHash, discardFirstRejectedReceipt, prepareDeletionReceipt, saveReceiptExpiry, setReceiptCleanup, type DeletionReceipt} from '@init/deletion_receipts';
import NetworkManager from '@managers/network_manager';
import SessionManager from '@managers/session_manager';
import {getCurrentUserId, querySystemValue} from '@queries/servers/system';
import {isErrorWithStatusCode} from '@utils/errors';

function authHeaders(headers?: Record<string, string>) {
    return Object.entries(headers ?? {}).filter(([key]) => key.toLowerCase() === 'authorization').map(([, value]) => value);
}

async function captureSession(serverUrl: string, userId: string) {
    const database = DatabaseManager.serverDatabases[serverUrl]?.database;
    const client = NetworkManager.getExistingClient(serverUrl);
    if (!client || client.getBaseRoute() !== serverUrl.replace(/\/+$/, '')) {
        return undefined;
    }
    const generation = getLoginGeneration(serverUrl);
    const currentHeaders = () => [...authHeaders(client.requestHeaders), ...authHeaders(client.apiClient?.config?.headers)];
    const original = currentHeaders();
    const token = await getStoredServerToken(serverUrl);
    if (!database || !token) {
        return undefined;
    }
    const authorization = HEADER_BEARER + ' ' + token;
    const unchanged = () => !isLoginInProgress(serverUrl) && getLoginGeneration(serverUrl) === generation &&
        DatabaseManager.serverDatabases[serverUrl]?.database === database && NetworkManager.getExistingClient(serverUrl) === client;
    const stillOwner = async (requireSelected = false) => {
        if (!unchanged()) {
            return false;
        }
        const [uid, stored, selected] = await Promise.all([
            getCurrentUserId(database), getStoredServerToken(serverUrl), requireSelected ? DatabaseManager.getActiveServerUrl() : serverUrl,
        ]);
        const current = currentHeaders();
        return unchanged() && uid === userId && selected === serverUrl && stored === token &&
            current.length === original.length && current.every((header, i) => header === original[i] && header === authorization);
    };
    const verifyIdentity = async () => {
        if (!await stillOwner(true)) {
            return false;
        }
        if (original.length) {
            return true;
        }

        // A wrapper used for discovery can have no JS bearer even when native requests use a cookie.
        // Prove the keychain bearer alone belongs to this database UID before using it for admission.
        try {
            return await client.verifyAccountDeletionUser(authorization) === userId && await stillOwner(true);
        } catch {
            return false;
        }
    };
    return {client, stillOwner, token, authorization, verifyIdentity};
}

export async function finishRecoveredDeletion(record: DeletionReceipt, showRecoveryOnFailure = false) {
    if (record.cleanup === 'done') {
        return true;
    }
    const {serverUrl, userId} = record;
    let hash = record.tokenHash;
    if (!hash) {
        const session = await captureSession(serverUrl, userId);
        if (!session || !await session.verifyIdentity()) {
            return false;
        }
        hash = await deletionTokenHash(session.token);
    }
    const pending = await setReceiptCleanup(record.receipt, 'pending', hash, record.attempts);
    if (!pending) {
        return false;
    }
    if (pending.cleanup === 'done') {
        return true;
    }
    const stillOwner = async () => {
        if (isLoginInProgress(serverUrl)) {
            return false;
        }
        const database = DatabaseManager.serverDatabases[serverUrl]?.database;
        if (database) {
            const current = await querySystemValue(database, 'currentUserId').fetch();
            if (current.length && current[0].value !== userId) {
                return false;
            }
        }
        const stored = await getStoredServerToken(serverUrl);
        const current = NetworkManager.getExistingClient(serverUrl);
        const headers = [...authHeaders(current?.requestHeaders), ...authHeaders(current?.apiClient?.config?.headers)];
        if (stored && await deletionTokenHash(stored) !== hash) {
            return false;
        }
        const matches = await Promise.all(headers.map(async (auth) =>
            auth.startsWith(HEADER_BEARER + ' ') && await deletionTokenHash(auth.slice(HEADER_BEARER.length + 1)) === hash,
        ));
        if (matches.includes(false)) {
            return false;
        }
        return !isLoginInProgress(serverUrl) && database === DatabaseManager.serverDatabases[serverUrl]?.database;
    };
    return SessionManager.logoutDeletedAccount(serverUrl, stillOwner, () => setReceiptCleanup(record.receipt, 'done', hash, record.attempts), showRecoveryOnFailure);
}

export async function submitAccountDeletion(serverUrl: string, userId: string, password: string, mfaCode: string) {
    const session = await captureSession(serverUrl, userId);
    if (!session || !await session.verifyIdentity()) {
        return 'previousAccount';
    }
    const {client, stillOwner, token, authorization} = session;
    const admission = await withSessionTransition(serverUrl, async () => {
        if (!await stillOwner(true)) {
            return undefined;
        }
        const record = await prepareDeletionReceipt(serverUrl, userId, await deletionTokenHash(token));
        if (!await stillOwner(true)) {
            await discardFirstRejectedReceipt(record.receipt);
            return undefined;
        }
        return {record, response: client.requestAccountDeletion(password, mfaCode, record.receipt, authorization)};
    });
    if (!admission) {
        return 'previousAccount';
    }

    const {record} = admission;
    let status: DeletionStatus;
    try {
        status = await admission.response;
    } catch (error) {
        if (isErrorWithStatusCode(error) && ([400, 403].includes(error.status_code) || ('rejected' in error && error.rejected === true))) {
            await discardFirstRejectedReceipt(record.receipt);
            return 'rejected';
        }
        try {
            status = await getAnonymousDeletionStatus(serverUrl, record.receipt);
        } catch {
            return 'uncertain';
        }
    }

    if (status.expires_at) {
        await saveReceiptExpiry(record.receipt, status.expires_at);
    }
    if (!await stillOwner()) {
        return 'previousAccount';
    }
    return await finishRecoveredDeletion(record, true) ? 'accepted' : 'previousAccount';
}
