// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import DatabaseManager from '@database/manager';
import NetworkManager from '@managers/network_manager';
import {queryPreferencesByCategoryAndName} from '@queries/servers/preference';

import {refreshUserBlocks, userBlockState} from './user_blocks';

jest.mock('@managers/network_manager');

const server = 'blocks-test';

it('protects reserved rows across full preference sync and failed invalidation, then reconciles removal', async () => {
    await DatabaseManager.init([server]);
    const {database, operator} = DatabaseManager.getServerDatabaseAndOperator(server);
    try {
        await operator.handleSystem({systems: [{id: 'currentUserId', value: 'actor'}], prepareRecordsOnly: false});
        const getUserBlocks = jest.fn().mockResolvedValueOnce({user_ids: ['peer']}).mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce({user_ids: []});
        jest.mocked(NetworkManager.getClient).mockReturnValue({getUserBlocks, requestHeaders: {}} as never);
        await refreshUserBlocks(server);
        expect(userBlockState(database).value.ids).toEqual(['peer']);
        await operator.handlePreferences({preferences: [{user_id: 'actor', category: 'display_settings', name: 'clock', value: 'true'}], sync: true, prepareRecordsOnly: false});
        const rows = queryPreferencesByCategoryAndName(database, 'blocked_user');
        expect((await rows.fetch()).map((r) => r.name)).toEqual(['peer']);
        const retry = refreshUserBlocks(server);
        expect(userBlockState(database).value.status).not.toBe('ready');
        await retry;
        expect(userBlockState(database).value.status).toBe('error');
        expect(userBlockState(database).value.ids).toEqual(['peer']);
        await refreshUserBlocks(server);
        expect(userBlockState(database).value.status).toBe('ready');
        expect(await rows.fetchCount()).toBe(0);
    } finally {
        await DatabaseManager.destroyServerDatabase(server);
    }
});

it('discards an in-flight snapshot after invalidation and never applies a response to a replacement actor', async () => {
    await DatabaseManager.init([server]);
    const {database, operator} = DatabaseManager.getServerDatabaseAndOperator(server);
    const setOwner = (value: string) => operator.handleSystem({systems: [{id: 'currentUserId', value}], prepareRecordsOnly: false});
    let started!: () => void;
    let release!: (response: {user_ids: string[]}) => void;
    const waitForRequest = () => new Promise<void>((resolve) => {
        started = resolve;
    });
    const delayed = () => new Promise<{user_ids: string[]}>((resolve) => {
        release = resolve;
        started();
    });
    try {
        await setOwner('a');
        const getUserBlocks = jest.fn().mockImplementationOnce(delayed).mockResolvedValueOnce({user_ids: ['latest']}).mockImplementationOnce(delayed);
        jest.mocked(NetworkManager.getClient).mockReturnValue({getUserBlocks, requestHeaders: {}} as never);
        const first = waitForRequest();
        const refresh = refreshUserBlocks(server);
        await first;
        const dirty = refreshUserBlocks(server);
        release({user_ids: ['obsolete']});
        await Promise.all([refresh, dirty]);
        expect(userBlockState(database).value.ids).toEqual(['latest']);
        const second = waitForRequest();
        const stale = refreshUserBlocks(server);
        await second;
        await setOwner('b');
        release({user_ids: ['wrong-account']});
        await stale;
        const stored = await queryPreferencesByCategoryAndName(database, 'blocked_user').fetch();
        expect(stored.map((row) => [row.userId, row.name])).toEqual([['a', 'latest']]);
    } finally {
        await DatabaseManager.destroyServerDatabase(server);
    }
});
