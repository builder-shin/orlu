// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

// Use the real DatabaseManager (not the mock) to test ZPM wiring.
jest.unmock('@database/manager');

// Replace SQLiteAdapter with LokiJS so the real manager works in Jest.
jest.mock('@nozbe/watermelondb/adapters/sqlite', () => {
    const LokiJSAdapter = require('@nozbe/watermelondb/adapters/lokijs').default;
    return {
        __esModule: true,
        default: LokiJSAdapter,
    };
});

// Mock @queries/app/servers to break the circular dependency with @database/manager.
jest.mock('@queries/app/servers', () => ({
    getServer: jest.fn(),
}));

jest.mock('@utils/orlu_managed', () => ({
    getIOSAppGroupDetails: jest.fn(() => ({
        appGroupIdentifier: 'group.test',
        appGroupSharedDirectory: '/tmp/test',
        appGroupDatabase: '/tmp/test/databases',
    })),
    deleteIOSDatabase: jest.fn(),
    renameIOSDatabase: jest.fn(),
}));

jest.mock('@helpers/database/upgrade', () => ({
    beforeUpgrade: jest.fn(),
}));

jest.mock('@init/credentials', () => ({
    removePreauthSecret: jest.fn(),
}));

import {Platform} from 'react-native';

import DatabaseManager from '@database/manager';
import {removePreauthSecret} from '@init/credentials';
import {getServer} from '@queries/app/servers';
import {deleteIOSDatabase} from '@utils/orlu_managed';

import type ServersModel from '@typings/database/models/app/servers';

const serverUrl = 'https://zpm-test.example.com';

describe('DatabaseManager ZPM wiring', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    afterEach(() => {
        jest.restoreAllMocks();
    });

    it('createServerDatabase deletes stale SQLite files when persistenceFlag is zero-persistence', async () => {
        jest.mocked(getServer).mockResolvedValue({persistenceFlag: 'zero-persistence'} as unknown as ServersModel);
        const deleteDbSpy = jest.spyOn(DatabaseManager as any, 'deleteServerDatabaseFiles').mockResolvedValue(undefined);

        await DatabaseManager.createServerDatabase({
            config: {dbName: serverUrl, serverUrl},
        });

        expect(deleteDbSpy).toHaveBeenCalledWith(serverUrl);
    });

    it('createServerDatabase does not delete SQLite files when persistenceFlag is not set', async () => {
        jest.mocked(getServer).mockResolvedValue({persistenceFlag: ''} as unknown as ServersModel);
        const deleteDbSpy = jest.spyOn(DatabaseManager as any, 'deleteServerDatabaseFiles').mockResolvedValue(undefined);

        await DatabaseManager.createServerDatabase({
            config: {dbName: serverUrl, serverUrl},
        });

        expect(deleteDbSpy).not.toHaveBeenCalled();
    });

    it('createServerDatabase does not delete SQLite files when persistenceFlag is wiped', async () => {
        jest.mocked(getServer).mockResolvedValue({persistenceFlag: 'wiped'} as unknown as ServersModel);
        const deleteDbSpy = jest.spyOn(DatabaseManager as any, 'deleteServerDatabaseFiles').mockResolvedValue(undefined);

        await DatabaseManager.createServerDatabase({
            config: {dbName: serverUrl, serverUrl},
        });

        expect(deleteDbSpy).not.toHaveBeenCalled();
    });
});

it('keeps the server row retryable when native SQLite removal reports a failure', async () => {
    const os = Platform.OS;
    const previous = DatabaseManager.appDatabase;
    Platform.OS = 'ios';
    try {
        DatabaseManager.appDatabase = {database: {write: (callback: () => Promise<void>) => callback()}} as NonNullable<typeof previous>;
        const destroyPermanently = jest.fn().mockResolvedValue(undefined);
        jest.mocked(getServer).mockResolvedValue({destroyPermanently} as unknown as ServersModel);
        jest.mocked(removePreauthSecret).mockResolvedValue(true);
        jest.mocked(deleteIOSDatabase).mockResolvedValueOnce({success: false, error: 'I/O'}).mockResolvedValue({success: true, error: ''});
        await expect(DatabaseManager.destroyServerDatabase(serverUrl, true)).rejects.toThrow('Database file removal incomplete');
        expect(destroyPermanently).not.toHaveBeenCalled();
        await expect(DatabaseManager.destroyServerDatabase(serverUrl, true)).resolves.toBeUndefined();
        expect(destroyPermanently).toHaveBeenCalledTimes(1);
    } finally {
        DatabaseManager.appDatabase = previous;
        Platform.OS = os;
    }
});
