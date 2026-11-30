// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

// A new login must not publish its credential/DB while the previous local session is being wiped.
const transitions = new Map<string, Promise<void>>();

export async function withSessionTransition<T>(serverUrl: string, operation: () => Promise<T>): Promise<T> {
    const previous = transitions.get(serverUrl);
    const result = previous ? previous.then(operation) : Promise.resolve().then(operation);
    const settled = result.then(() => undefined, () => undefined);
    transitions.set(serverUrl, settled);
    try {
        return await result;
    } finally {
        if (transitions.get(serverUrl) === settled) {
            transitions.delete(serverUrl);
        }
    }
}

// Register a login before the native transport can publish its token. Only registration waits for
// an in-progress local wipe. Status lookups and the login's network requests run without a lock.
const logins = new Map<string, number>();
const generations = new Map<string, symbol>();
export const getLoginGeneration = (serverUrl: string) => generations.get(serverUrl);
export const isLoginInProgress = (serverUrl: string) => logins.has(serverUrl);

export async function withLoginTransition<T>(serverUrl: string, login: () => Promise<T>): Promise<T> {
    await withSessionTransition(serverUrl, async () => {
        generations.set(serverUrl, Symbol());
        logins.set(serverUrl, (logins.get(serverUrl) ?? 0) + 1);
    });
    try {
        return await login();
    } finally {
        const remaining = (logins.get(serverUrl) ?? 1) - 1;
        if (remaining) {
            logins.set(serverUrl, remaining);
        } else {
            logins.delete(serverUrl);
        }
    }
}
