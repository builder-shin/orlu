// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {Buffer} from 'buffer';

import * as Keychain from 'react-native-keychain';

import {discardFirstRejectedReceipt, getDeletionReceipts, prepareDeletionReceipt, setReceiptCleanup} from './deletion_receipts';

jest.mock('expo-crypto', () => ({getRandomBytes: require('crypto').randomBytes}));
jest.mock('react-native-keychain', () => ({
    getGenericPassword: jest.fn(),
    setGenericPassword: jest.fn(),
    resetGenericPassword: jest.fn(),
    SECURITY_LEVEL: {SECURE_SOFTWARE: 'software'},
    ACCESSIBLE: {WHEN_UNLOCKED_THIS_DEVICE_ONLY: 'device'},
}));

describe('deletion receipts', () => {
    beforeEach(() => {
        let value: string;
        jest.mocked(Keychain.resetGenericPassword).mockImplementation(async () => {
            value = '';
            return true;
        });
        jest.mocked(Keychain.getGenericPassword).mockImplementation(async () => (value ? {password: value} as Keychain.UserCredentials : false));
        jest.mocked(Keychain.setGenericPassword).mockImplementation(async (_name, password) => {
            value = password;
            return {service: 'receipts', storage: 'KeystoreAESGCM'} as Keychain.Result;
        });
    });

    it('retains independent canonical secrets for different accounts and reuses the original on retry', async () => {
        const [a, b, retry] = await Promise.all(['a', 'b', 'a'].map((id) => prepareDeletionReceipt('https://server', id)));
        expect(a.receipt).toHaveLength(43);
        expect(Buffer.from(a.receipt, 'base64url').toString('base64url')).toBe(a.receipt);
        expect(b.receipt === a.receipt).toBe(false);
        expect(retry.receipt === a.receipt).toBe(true);
        expect(await getDeletionReceipts()).toHaveLength(2);
    });

    it('discards a first rejected receipt but preserves an earlier ambiguous or concurrent attempt', async () => {
        const first = await prepareDeletionReceipt('server', 'a', 'binding');
        await discardFirstRejectedReceipt(first.receipt);
        expect(await getDeletionReceipts()).toEqual([]);
        const uncertain = await prepareDeletionReceipt('server', 'a', 'binding');
        const retry = await prepareDeletionReceipt('server', 'a', 'binding');
        await discardFirstRejectedReceipt(uncertain.receipt);
        expect((await getDeletionReceipts())[0]).toMatchObject({receipt: retry.receipt, attempts: 2});
    });

    it('reuses A’s uncertain receipt with the new authenticated session and refuses the stale attempt', async () => {
        const first = await prepareDeletionReceipt('server', 'a', 'old');
        const retry = await prepareDeletionReceipt('server', 'a', 'new');
        expect(retry.receipt === first.receipt).toBe(true);
        expect(retry.tokenHash).toBe('new');
        expect(await setReceiptCleanup(first.receipt, 'pending', 'old', first.attempts)).toBeUndefined();
        expect((await setReceiptCleanup(retry.receipt, 'pending', 'new', retry.attempts))?.cleanup).toBe('pending');
    });

    it('refuses to send a secret when the native write fails', async () => {
        jest.mocked(Keychain.setGenericPassword).mockResolvedValue(false);
        await expect(prepareDeletionReceipt('https://server', 'a')).rejects.toThrow();
    });
});
