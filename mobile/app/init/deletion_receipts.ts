// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {Buffer} from 'buffer';

import {CryptoDigestAlgorithm, digestStringAsync, getRandomBytes} from 'expo-crypto';
import * as Keychain from 'react-native-keychain';

export const RECEIPT_SERVICE = 'orlu.account-deletion.receipts';

export type DeletionReceipt = {
    serverUrl: string;
    userId: string;
    requestedAt: number;
    receipt: string;
    expiresAt?: number;
    attempts?: number;
    tokenHash?: string;
    cleanup?: 'pending' | 'done';
};

export async function getDeletionReceipts(): Promise<DeletionReceipt[]> {
    const entry = await Keychain.getGenericPassword({service: RECEIPT_SERVICE});
    if (!entry) {
        return [];
    }

    // Never overwrite a malformed or unreadable keychain entry with a new secret.
    const records: DeletionReceipt[] = JSON.parse(entry.password);
    if (!Array.isArray(records) || !records.every((r) => r.userId && r.serverUrl && r.requestedAt > 0 && /^[A-Za-z0-9_-]{42}[AEIMQUYcgkosw048]$/.test(r.receipt))) {
        throw new Error('Invalid deletion receipt storage');
    }
    return records;
}

let pendingWrite = Promise.resolve();

async function updateReceipts<T>(change: (records: DeletionReceipt[]) => T) {
    const result = pendingWrite.then(async () => {
        const records = await getDeletionReceipts();
        const before = JSON.stringify(records);
        const value = change(records);
        const after = JSON.stringify(records);
        if (before !== after) {
            const stored = records.length ? await Keychain.setGenericPassword('receipts', after, {
                service: RECEIPT_SERVICE,
                accessible: Keychain.ACCESSIBLE.WHEN_UNLOCKED_THIS_DEVICE_ONLY,
                securityLevel: Keychain.SECURITY_LEVEL.SECURE_SOFTWARE,
            }) : await Keychain.resetGenericPassword({service: RECEIPT_SERVICE});
            if (!stored) {
                throw new Error('Deletion receipt storage failed');
            }
        }
        return value;
    });
    pendingWrite = result.then(() => undefined, () => undefined);
    return result;
}

export const deletionTokenHash = (token: string) => digestStringAsync(CryptoDigestAlgorithm.SHA256, token);

export const prepareDeletionReceipt = (serverUrl: string, userId: string, tokenHash?: string) => updateReceipts((records) => {
    const existing = records.find((r) => r.serverUrl === serverUrl && r.userId === userId);
    if (existing) {
        existing.attempts = (existing.attempts ?? 1) + 1;

        // This attempt was authenticated as the same database UID before entering the journal.
        existing.tokenHash = tokenHash ?? existing.tokenHash;
        return existing;
    }
    const receipt = Buffer.from(getRandomBytes(32)).toString('base64').replace(/\+/g, '-').replace(/\//g, '_').replace(/[=]+$/, '');
    const record = {serverUrl, userId, requestedAt: Date.now(), receipt, attempts: 1, tokenHash};
    records.push(record);
    return record;
});

export const discardFirstRejectedReceipt = (receipt: string) => updateReceipts((records) => {
    const index = records.findIndex((r) => r.receipt === receipt && r.attempts === 1 && !r.cleanup && !r.expiresAt);
    if (index >= 0) {
        records.splice(index, 1);
    }
});

export const setReceiptCleanup = (receipt: string, state: 'pending' | 'done', tokenHash: string, attempts?: number) => updateReceipts((records) => {
    const existing = records.find((r) => r.receipt === receipt);
    if (!existing) {
        throw new Error('Missing local receipt');
    }
    if (existing.attempts !== attempts || (existing.tokenHash && existing.tokenHash !== tokenHash)) {
        return undefined;
    }
    if (existing.cleanup !== 'done') {
        existing.cleanup = state;
        existing.tokenHash ??= tokenHash;
    }
    return existing;
});

export const saveReceiptExpiry = (receipt: string, expiresAt: number) => updateReceipts((records) => {
    const existing = records.find((r) => r.receipt === receipt);
    if (existing) {
        existing.expiresAt = expiresAt;
    }
});

export const removeDeletionReceipt = (receipt: string) => updateReceipts((records) => {
    const index = records.findIndex((r) => r.receipt === receipt && r.cleanup !== 'pending');
    if (index !== -1) {
        records.splice(index, 1);
    }
});

export async function getActiveDeletionReceipts() {
    const records = await getDeletionReceipts();
    const now = Date.now();
    const expired = records.filter((r) => r.cleanup !== 'pending' && r.expiresAt && r.expiresAt <= now);
    await Promise.all(expired.map((r) => removeDeletionReceipt(r.receipt)));
    return records.filter((r) => r.cleanup === 'pending' || !r.expiresAt || r.expiresAt > now);
}
