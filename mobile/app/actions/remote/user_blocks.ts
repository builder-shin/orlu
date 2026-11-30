// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {Q, type Database} from '@nozbe/watermelondb';
import {BehaviorSubject} from 'rxjs';

import {getLoginGeneration} from '@actions/local/session/transition';
import {HEADER_AUTH} from '@client/rest/constants';
import {MM_TABLES} from '@constants/database';
import DatabaseManager from '@database/manager';
import NetworkManager from '@managers/network_manager';
import {getConfig, getCurrentUserId, observeCurrentUserId} from '@queries/servers/system';

import type PreferenceModel from '@typings/database/models/servers/preference';

export const BLOCKED_USER = 'blocked_user';

export type BlockSnapshot = {
    status: 'loading' | 'ready' | 'error';
    ids: string[];
    owner: string;
    enabled: boolean;
    generation?: symbol;
};

export const initialBlocks: BlockSnapshot = {status: 'loading', ids: [], owner: '', enabled: false};
const snapshots = new WeakMap<Database, BehaviorSubject<BlockSnapshot>>();
const requests = new WeakMap<Database, {dirty: boolean; promise: Promise<void>}>();

export function userBlockState(database: Database) {
    let subject = snapshots.get(database);
    if (!subject) {
        subject = new BehaviorSubject(initialBlocks);
        snapshots.set(database, subject);
        const active = subject;
        observeCurrentUserId(database).subscribe((id) => {
            if (active.value.owner && active.value.owner !== id) {
                active.next(initialBlocks);
            }
        });
    }
    return subject;
}

export function safetySession(serverUrl: string) {
    const {database} = DatabaseManager.getServerDatabaseAndOperator(serverUrl);
    const client = NetworkManager.getClient(serverUrl);
    const generation = getLoginGeneration(serverUrl);
    const authorization = client.requestHeaders[HEADER_AUTH];
    const current = () => DatabaseManager.serverDatabases[serverUrl]?.database === database &&
        getLoginGeneration(serverUrl) === generation && NetworkManager.getClient(serverUrl) === client && authorization === client.requestHeaders[HEADER_AUTH];
    return {database, client, generation, current};
}

async function fetchSnapshot(serverUrl: string, database: Database, request: {dirty: boolean}) {
    const state = userBlockState(database);
    const session = safetySession(serverUrl);
    if (database !== session.database) {
        return;
    }
    const owner = await getCurrentUserId(database);
    if (!owner || !session.current()) {
        return;
    }
    const config = await getConfig(database);
    const enabled = config?.EnableBasicSafety === 'true';
    const rows = database.get<PreferenceModel>(MM_TABLES.SERVER.PREFERENCE);
    const query = rows.query(Q.where('category', BLOCKED_USER), Q.where('user_id', owner));
    const stored = await query.fetch();
    if (!session.current() || request.dirty || await getCurrentUserId(database) !== owner || !session.current()) {
        return;
    }
    const pending: BlockSnapshot = {owner, enabled, generation: session.generation, ids: stored.map((row) => row.name), status: 'loading'};
    state.next(pending);
    try {
        let ids: string[];
        try {
            const response = await session.client.getUserBlocks();
            if (!Array.isArray(response.user_ids) || !response.user_ids.every((id) => typeof id === 'string' && id.length)) {
                throw new Error('Invalid block list');
            }
            ids = [...new Set(response.user_ids)];
        } catch (error) {
            // Only a confirmed older server with no stored protections can skip this endpoint.
            if (config?.Version && config.EnableBasicSafety === undefined && !stored.length && (error as {status_code?: number})?.status_code === 404) {
                ids = [];
            } else {
                throw error;
            }
        }
        await database.write(async () => {
            if (!session.current() || await getCurrentUserId(database) !== owner || !session.current() || request.dirty) {
                return;
            }
            const known = new Set(stored.map((row) => row.name));
            const next = new Set(ids);
            const changes = stored.filter((row) => !next.has(row.name)).map((row) => row.prepareDestroyPermanently());
            for (const id of ids) {
                if (!known.has(id)) {
                    changes.push(rows.prepareCreate((row) => {
                        row.userId = owner;
                        row.category = BLOCKED_USER;
                        row.name = id;
                        row.value = 'true';
                    }));
                }
            }
            if (changes.length) {
                await database.batch(...changes);
            }
            if (session.current() && !request.dirty) {
                state.next({...pending, ids, status: 'ready'});
            }
        });
    } catch {
        if (session.current() && !request.dirty && await getCurrentUserId(database) === owner && session.current()) {
            state.next({...pending, status: 'error'});
        }
    }
}

export function refreshUserBlocks(serverUrl: string): Promise<void> {
    const database = DatabaseManager.serverDatabases[serverUrl]?.database;
    if (!database) {
        return Promise.resolve();
    }
    const state = userBlockState(database);
    state.next({...state.value, status: 'loading'});
    const active = requests.get(database);
    if (active) {
        active.dirty = true;
        return active.promise;
    }

    const request = {dirty: false, promise: Promise.resolve()};
    requests.set(database, request);
    request.promise = (async () => {
        try {
            do {
                request.dirty = false;
                // eslint-disable-next-line no-await-in-loop
                await fetchSnapshot(serverUrl, database, request);
            } while (request.dirty);
        } catch {
            state.next({...state.value, status: 'error'});
        } finally {
            requests.delete(database);
        }
    })();
    return request.promise;
}

export async function changeUserBlock(serverUrl: string, owner: string, target: string, blocked: boolean) {
    const session = safetySession(serverUrl);
    if (!owner || owner !== await getCurrentUserId(session.database) || !session.current()) {
        throw new Error('Account changed');
    }
    await session.client.setUserBlock(target, blocked);
    if (!session.current()) {
        throw new Error('Account changed');
    }
    await refreshUserBlocks(serverUrl);
    const state = userBlockState(session.database).value;
    return session.current() && state.owner === owner && state.status === 'ready';
}
