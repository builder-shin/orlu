// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import * as Keychain from 'react-native-keychain';

import {withLoginTransition} from '@actions/local/session/transition';
import {getAnonymousDeletionStatus} from '@client/rest/account_deletion';
import DatabaseManager from '@database/manager';
import {getStoredServerToken} from '@init/credentials';
import {deletionTokenHash, discardFirstRejectedReceipt, prepareDeletionReceipt, setReceiptCleanup} from '@init/deletion_receipts';
import NetworkManager from '@managers/network_manager';
import SessionManager from '@managers/session_manager';
import {getCurrentUserId, querySystemValue} from '@queries/servers/system';

import {finishRecoveredDeletion, submitAccountDeletion} from './account_deletion';

jest.mock('@init/credentials');
jest.mock('@init/deletion_receipts');
jest.mock('@client/rest/account_deletion');
jest.mock('@managers/session_manager', () => ({logoutDeletedAccount: jest.fn()}));
jest.mock('@managers/network_manager');
jest.mock('@database/manager', () => ({getActiveServerUrl: jest.fn(), serverDatabases: {server: {database: {}}}}));
jest.mock('@queries/servers/system');

const record = {serverUrl: 'server', userId: 'a', receipt: 'receipt-for-unit-test', requestedAt: 1};
const status = {status: 'pending', requested_at: 1} as const;
const client = {getBaseRoute: () => 'server', requestHeaders: {} as Record<string, string>, verifyAccountDeletionUser: jest.fn(), requestAccountDeletion: jest.fn()};

beforeEach(() => {
    jest.resetAllMocks();
    client.requestHeaders.Authorization = 'BEARER first';
    jest.mocked(NetworkManager.getExistingClient).mockReturnValue(client as never);
    jest.mocked(getCurrentUserId).mockResolvedValue('a');
    jest.mocked(getStoredServerToken).mockResolvedValue('first');
    jest.mocked(DatabaseManager.getActiveServerUrl).mockResolvedValue('server');
    jest.mocked(prepareDeletionReceipt).mockResolvedValue(record);
});

it('does not send the request if secure storage fails', async () => {
    jest.mocked(prepareDeletionReceipt).mockRejectedValue(new Error('storage'));
    await expect(submitAccountDeletion('server', 'a', 'pw', '')).rejects.toThrow();
    expect(client.requestAccountDeletion).not.toHaveBeenCalled();
});

it.each([202, 401])('keeps the replacement account when the original request returns %s', async (code) => {
    client.requestAccountDeletion.mockImplementation(async () => {
        jest.mocked(getCurrentUserId).mockResolvedValue('b');
        client.requestHeaders.Authorization = 'BEARER second';
        if (code === 401) {
            throw Object.assign(new Error('revoked'), {status_code: 401});
        }
        return status;
    });
    jest.mocked(getAnonymousDeletionStatus).mockResolvedValue(status);
    const result = await submitAccountDeletion('server', 'a', 'pw', '');
    expect(result).toBe('previousAccount');
    expect(SessionManager.logoutDeletedAccount).not.toHaveBeenCalled();
});

it('keeps a lost response unresolved on anonymous 404 and does not log out', async () => {
    client.requestAccountDeletion.mockRejectedValue(new Error('network'));
    jest.mocked(getAnonymousDeletionStatus).mockRejectedValue({status_code: 404});
    expect(await submitAccountDeletion('server', 'a', 'pw', '')).toBe('uncertain');
    expect(getAnonymousDeletionStatus).toHaveBeenCalledWith('server', record.receipt);
    expect(SessionManager.logoutDeletedAccount).not.toHaveBeenCalled();
});

it.each([401, 403])('preserves the session on explicit credential rejection %i', async (code) => {
    client.requestAccountDeletion.mockRejectedValue({status_code: code, rejected: code === 401});
    expect(await submitAccountDeletion('server', 'a', 'pw', '')).toBe('rejected');
    expect(discardFirstRejectedReceipt).toHaveBeenCalledWith(record.receipt);
    expect(SessionManager.logoutDeletedAccount).not.toHaveBeenCalled();
});

it('recovers partial cleanup without a credential and protects a newer stored token or database owner', async () => {
    const pending = {...record, cleanup: 'pending' as const, tokenHash: 'binding-first', attempts: 1};
    const clear = jest.fn();
    jest.mocked(NetworkManager.getExistingClient).mockReturnValue(undefined as never);
    jest.mocked(deletionTokenHash).mockImplementation(async (t) => 'binding-' + t);
    jest.mocked(setReceiptCleanup).mockResolvedValue(pending);
    jest.mocked(SessionManager.logoutDeletedAccount).mockImplementation(async (_server, owns, finish) => {
        if (!await owns()) {
            return false;
        }
        clear();
        await finish();
        return true;
    });
    const current = jest.fn();
    jest.mocked(querySystemValue).mockReturnValue({fetch: current} as unknown as ReturnType<typeof querySystemValue>);
    current.mockResolvedValue([{value: 'b'}]);
    expect(await finishRecoveredDeletion(pending)).toBe(false);
    current.mockResolvedValue([]);
    jest.mocked(getStoredServerToken).mockResolvedValueOnce('second').mockResolvedValue(undefined);
    expect(await finishRecoveredDeletion(pending)).toBe(false);
    expect(clear).not.toHaveBeenCalled();
    expect(await finishRecoveredDeletion(pending)).toBe(true);
    expect(clear).toHaveBeenCalledTimes(1);
    expect(setReceiptCleanup).toHaveBeenCalledWith(pending.receipt, 'done', pending.tokenHash, pending.attempts);
});

it('uses the selected server keychain bearer only after isolated identity verification when the wrapper has none', async () => {
    delete client.requestHeaders.Authorization;
    client.verifyAccountDeletionUser.mockResolvedValue('a');
    client.requestAccountDeletion.mockResolvedValue(status);
    jest.mocked(deletionTokenHash).mockResolvedValue('binding');
    jest.mocked(prepareDeletionReceipt).mockResolvedValue({...record, attempts: 1, tokenHash: 'binding'});
    jest.mocked(setReceiptCleanup).mockResolvedValue({...record, attempts: 1, tokenHash: 'binding', cleanup: 'pending'});
    jest.mocked(SessionManager.logoutDeletedAccount).mockResolvedValue(true);
    expect(await submitAccountDeletion('server', 'a', 'pw', '')).toBe('accepted');
    expect(client.verifyAccountDeletionUser).toHaveBeenCalledWith('BEARER first');
    expect(client.requestAccountDeletion).toHaveBeenCalledWith('pw', '', record.receipt, 'BEARER first');
});

it.each(['invalid bearer', 'different UID', 'B login', 'stored token changed', 'selected server changed', 'explicit mismatched header'])(
    'does not submit after %s during identity verification', async (scenario) => {
        delete client.requestHeaders.Authorization;
        if (scenario === 'explicit mismatched header') {
            client.requestHeaders.Authorization = 'BEARER other';
        }
        client.verifyAccountDeletionUser.mockImplementation(async () => {
            if (scenario === 'invalid bearer') {
                throw new Error('HTTP 401');
            }
            if (scenario === 'B login') {
                await withLoginTransition('server', async () => undefined);
            }
            if (scenario === 'stored token changed') {
                jest.mocked(getStoredServerToken).mockResolvedValue('second');
            }
            if (scenario === 'selected server changed') {
                jest.mocked(DatabaseManager.getActiveServerUrl).mockResolvedValue('other');
            }
            return scenario === 'different UID' ? 'b' : 'a';
        });
        expect(await submitAccountDeletion('server', 'a', 'pw', '')).toBe('previousAccount');
        expect(client.requestAccountDeletion).not.toHaveBeenCalled();
        expect(prepareDeletionReceipt).not.toHaveBeenCalled();
    },
);

it('uses the original uncertain receipt on a verified login with a new token and cleans that session on acceptance', async () => {
    const store = jest.requireActual<typeof import('@init/deletion_receipts')>('@init/deletion_receipts');
    const receipt = 'A'.repeat(43);
    let payload = JSON.stringify([{...record, receipt, attempts: 1, tokenHash: 'binding-first'}]);
    const read = jest.spyOn(Keychain, 'getGenericPassword').mockImplementation(async () => ({password: payload} as Keychain.UserCredentials));
    const write = jest.spyOn(Keychain, 'setGenericPassword').mockImplementation(async (_name, value) => {
        payload = value;
        return {service: 'unit-test'} as Keychain.Result;
    });
    try {
        jest.mocked(deletionTokenHash).mockImplementation(async (t) => 'binding-' + t);
        jest.mocked(prepareDeletionReceipt).mockImplementation(store.prepareDeletionReceipt);
        jest.mocked(setReceiptCleanup).mockImplementation(store.setReceiptCleanup);
        jest.mocked(querySystemValue).mockReturnValue({fetch: async () => [{value: 'a'}]} as unknown as ReturnType<typeof querySystemValue>);
        jest.mocked(NetworkManager.getExistingClient).mockReturnValue(client as never);
        jest.mocked(SessionManager.logoutDeletedAccount).mockImplementation(async (_server, owns, finish) => {
            if (!await owns()) {
                return false;
            }
            await finish();
            return true;
        });
        client.requestAccountDeletion.mockRejectedValueOnce(new Error('lost response')).mockResolvedValue(status);
        jest.mocked(getAnonymousDeletionStatus).mockRejectedValue({status_code: 404});
        expect(await submitAccountDeletion('server', 'a', 'pw', '')).toBe('uncertain');
        await withLoginTransition('server', async () => {
            client.requestHeaders.Authorization = 'BEARER second';
            jest.mocked(getStoredServerToken).mockResolvedValue('second');
        });
        expect(await submitAccountDeletion('server', 'a', 'pw', '')).toBe('accepted');
        expect(client.requestAccountDeletion).toHaveBeenNthCalledWith(1, 'pw', '', receipt, 'BEARER first');
        expect(client.requestAccountDeletion).toHaveBeenNthCalledWith(2, 'pw', '', receipt, 'BEARER second');
        expect(await store.getDeletionReceipts()).toEqual([expect.objectContaining({receipt, userId: 'a', tokenHash: 'binding-second', cleanup: 'done'})]);
    } finally {
        read.mockRestore();
        write.mockRestore();
    }
});
