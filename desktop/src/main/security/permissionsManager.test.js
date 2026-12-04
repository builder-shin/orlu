// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import fs from 'fs';

import {shell, systemPreferences} from 'electron';

import MainWindow from 'app/mainWindow/mainWindow';
import MessageModal from 'app/mainWindow/modals/messageModal';
import WebContentsManager from 'app/views/webContentsManager';
import Config from 'common/config';
import {migratePermissions} from 'common/config/migrationPreferences';
import {Logger} from 'common/log';
import ServerManager from 'common/servers/serverManager';
import {parseURL, isTrustedURL} from 'common/utils/url';
import {localizeMessage} from 'main/i18nManager';

import {PermissionsManager} from './permissionsManager';

jest.mock('fs', () => ({
    readFileSync: jest.fn(),
    writeFile: jest.fn(),
}));

jest.mock('electron', () => ({
    app: {
        name: 'Orlu',
    },
    ipcMain: {
        on: jest.fn(),
        handle: jest.fn(),
    },
    shell: {
        openExternal: jest.fn(),
    },
    systemPreferences: {
        getMediaAccessStatus: jest.fn(),
        askForMediaAccess: jest.fn(),
    },
}));

jest.mock('common/utils/url', () => ({
    parseURL: jest.fn(),
    isTrustedURL: jest.fn(),
}));

jest.mock('common/config', () => ({
    data: {
        trustedEmbeddedMediaOrigins: [],
    },
    registryData: {
        servers: [
            {url: 'http://gposerver.com'},
        ],
    },
}));

jest.mock('common/config/migrationPreferences', () => ({
    migratePermissions: jest.fn(),
}));

jest.mock('main/i18nManager', () => ({
    appDisplayName: () => 'Orlu',
    localizeMessage: jest.fn(),
}));
jest.mock('common/views/viewManager', () => ({
    getViewByWebContentsId: jest.fn(),
    on: jest.fn(),
}));
jest.mock('app/mainWindow/mainWindow', () => ({
    get: jest.fn(),
    on: jest.fn(),
}));
jest.mock('common/servers/serverManager', () => ({
    updateCurrentServer: jest.fn(),
}));
jest.mock('app/mainWindow/modals/messageModal', () => ({
    __esModule: true,
    default: {
        showMessageModal: jest.fn(),
    },
}));

jest.mock('app/views/webContentsManager', () => ({
    getViewByWebContentsId: jest.fn(),
    getServerURLByViewId: jest.fn(),
}));

// The global common/log mock gives every Logger the same functions, so this sees PermissionsManager's log calls
const log = new Logger();

describe('main/PermissionsManager', () => {
    describe('constructor', () => {
        let writeToFile;

        beforeEach(() => {
            writeToFile = jest.spyOn(PermissionsManager.prototype, 'writeToFile').mockResolvedValue();
        });

        afterEach(() => {
            writeToFile.mockRestore();
            migratePermissions.mockReset();
        });

        it('should write the permissions file after migrating it', () => {
            migratePermissions.mockReturnValue(true);
            const permissionsManager = new PermissionsManager('anyfile.json');
            expect(migratePermissions).toHaveBeenCalledWith(permissionsManager.json);
            expect(writeToFile).toHaveBeenCalled();
        });

        it('should not write the permissions file when there was nothing to migrate', () => {
            migratePermissions.mockReturnValue(false);
            const permissionsManager = new PermissionsManager('anyfile.json');
            expect(migratePermissions).toHaveBeenCalledWith(permissionsManager.json);
            expect(writeToFile).not.toHaveBeenCalled();
        });

        it('should log a failure to write the migrated permissions instead of rejecting', async () => {
            migratePermissions.mockReturnValue(true);
            const error = new Error('EACCES');
            writeToFile.mockRejectedValue(error);
            const permissionsManager = new PermissionsManager('anyfile.json');
            await new Promise((resolve) => setImmediate(resolve));
            expect(log.error).toHaveBeenCalledWith('Failed to save the migrated permissions', {error});
            expect(permissionsManager.json).toBeDefined();
        });
    });

    describe('setForServer', () => {
        beforeEach(() => {
            systemPreferences.getMediaAccessStatus.mockClear();
            systemPreferences.askForMediaAccess.mockClear();
        });

        if (process.platform !== 'linux') {
            it('should ask for media permission when is not granted but the user explicitly granted it', () => {
                systemPreferences.getMediaAccessStatus.mockReturnValue('denied');
                const permissionsManager = new PermissionsManager('anyfile.json');
                permissionsManager.setForServer({url: new URL('http://anyurl.com')}, {media: {allowed: true}});
                expect(systemPreferences.askForMediaAccess).toHaveBeenNthCalledWith(1, 'microphone');
                expect(systemPreferences.askForMediaAccess).toHaveBeenNthCalledWith(2, 'camera');
            });
        }

        if (process.platform !== 'linux') {
            it('PM-U06: should not call askForMediaAccess when OS has already granted access', () => {
                systemPreferences.getMediaAccessStatus.mockReturnValue('granted');
                const permissionsManager = new PermissionsManager('anyfile.json');
                permissionsManager.setForServer(
                    {url: new URL('http://anyurl.com')},
                    {media: {allowed: true}},
                );
                expect(systemPreferences.askForMediaAccess).not.toHaveBeenCalled();
            });
        }

        it('PM-U07: should skip all media access checks on Linux', () => {
            const originalPlatform = process.platform;
            Object.defineProperty(process, 'platform', {value: 'linux', configurable: true});
            try {
                const permissionsManager = new PermissionsManager('anyfile.json');
                permissionsManager.setForServer(
                    {url: new URL('http://anyurl.com')},
                    {media: {allowed: true}},
                );
                expect(systemPreferences.getMediaAccessStatus).not.toHaveBeenCalled();
                expect(systemPreferences.askForMediaAccess).not.toHaveBeenCalled();
            } finally {
                Object.defineProperty(process, 'platform', {value: originalPlatform, configurable: true});
            }
        });
    });

    it('PM-U05: should open the correct ms-settings URLs for Windows camera and microphone', () => {
        const {ipcMain} = require('electron');
        // eslint-disable-next-line no-new
        new PermissionsManager('anyfile.json');

        const cameraHandler = ipcMain.on.mock.calls.find(([ch]) => ch === 'open-windows-camera-preferences')?.[1];
        const micHandler = ipcMain.on.mock.calls.find(([ch]) => ch === 'open-windows-microphone-preferences')?.[1];

        cameraHandler();
        expect(shell.openExternal).toHaveBeenCalledWith('ms-settings:privacy-webcam');

        micHandler();
        expect(shell.openExternal).toHaveBeenCalledWith('ms-settings:privacy-microphone');
    });

    describe('handlePermissionRequest', () => {
        const env = process.env;

        beforeEach(() => {
            process.env = {...env, NODE_ENV: 'jest'};
            MainWindow.get.mockReturnValue({
                webContents: {id: 1},
                isMinimized: jest.fn(() => false),
                isVisible: jest.fn(() => true),
                restore: jest.fn(),
                show: jest.fn(),
                focus: jest.fn(),
            });
            WebContentsManager.getViewByWebContentsId.mockImplementation((id) => {
                if (id === 2) {
                    return {id: 'view-2'};
                }
                if (id === 4) {
                    return {id: 'view-4'};
                }
                if (id === 5) {
                    return {id: 'view-5'};
                }

                return null;
            });
            WebContentsManager.getServerURLByViewId.mockImplementation((viewId) => {
                if (viewId === 'view-2') {
                    return new URL('http://anyurl.com');
                }
                if (viewId === 'view-4') {
                    return new URL('http://gposerver.com');
                }
                if (viewId === 'view-5') {
                    return new URL('http://wrongurl.com');
                }
                return null;
            });
            parseURL.mockImplementation((url) => {
                try {
                    return new URL(url);
                } catch {
                    return null;
                }
            });
            isTrustedURL.mockImplementation((url, baseURL) => url.toString().startsWith(baseURL.toString()));
            Config.registryData.servers = [
                {
                    url: 'http://gposerver.com',
                },
            ];
            Config.data.trustedEmbeddedMediaOrigins = [];
        });

        afterEach(() => {
            jest.resetAllMocks();
            process.env = env;
        });

        it('should deny if the permission is not supported', async () => {
            const permissionsManager = new PermissionsManager('anyfile.json');
            const cb = jest.fn();
            await permissionsManager.handlePermissionRequest({}, 'some-other-permission', cb, {securityOrigin: 'http://anyurl.com'});
            expect(cb).toHaveBeenCalledWith(false);
        });

        it('should allow if the request came from the main window', async () => {
            const permissionsManager = new PermissionsManager('anyfile.json');
            const cb = jest.fn();
            await permissionsManager.handlePermissionRequest({id: 1}, 'media', cb, {securityOrigin: 'http://anyurl.com'});
            expect(cb).toHaveBeenCalledWith(true);
        });

        it('should deny if the URL is malformed', async () => {
            const permissionsManager = new PermissionsManager('anyfile.json');
            const cb = jest.fn();
            await permissionsManager.handlePermissionRequest({id: 2}, 'media', cb, {securityOrigin: 'abadurl!?'});
            expect(cb).toHaveBeenCalledWith(false);
        });

        it('should deny if the server URL can not be found', async () => {
            const permissionsManager = new PermissionsManager('anyfile.json');
            const cb = jest.fn();
            await permissionsManager.handlePermissionRequest({id: 5}, 'media', cb, {securityOrigin: 'http://anyurl.com'});
            expect(cb).toHaveBeenCalledWith(false);
        });

        it('should allow if the URL is a GPO configured server', async () => {
            const permissionsManager = new PermissionsManager('anyfile.json');
            const cb = jest.fn();
            await permissionsManager.handlePermissionRequest({id: 4}, 'media', cb, {securityOrigin: 'http://gposerver.com'});
            expect(cb).toHaveBeenCalledWith(true);
        });

        it('should deny if the URL is not trusted', async () => {
            const permissionsManager = new PermissionsManager('anyfile.json');
            const cb = jest.fn();
            await permissionsManager.handlePermissionRequest({id: 2}, 'media', cb, {securityOrigin: 'http://wrongurl.com'});
            expect(cb).toHaveBeenCalledWith(false);
        });

        it('should deny media from an embedded origin that is not explicitly trusted', async () => {
            const permissionsManager = new PermissionsManager('anyfile.json');
            const cb = jest.fn();
            await permissionsManager.handlePermissionRequest({id: 2}, 'media', cb, {securityOrigin: 'http://meet.anyurl.com'});
            expect(cb).toHaveBeenCalledWith(false);
        });

        it('should allow media from an explicitly trusted embedded origin using the server permission', async () => {
            Config.data.trustedEmbeddedMediaOrigins = [
                {
                    serverOrigin: 'http://anyurl.com',
                    embeddedOrigin: 'http://meet.anyurl.com',
                },
            ];
            const permissionsManager = new PermissionsManager('anyfile.json');
            permissionsManager.json = {
                'http://anyurl.com': {
                    media: {
                        allowed: true,
                    },
                },
            };
            const cb = jest.fn();
            await permissionsManager.handlePermissionRequest({id: 2}, 'media', cb, {securityOrigin: 'http://meet.anyurl.com'});
            expect(cb).toHaveBeenCalledWith(true);
            expect(MessageModal.showMessageModal).not.toHaveBeenCalled();
        });

        it('should store media decisions for trusted embedded origins on the server origin', async () => {
            Config.data.trustedEmbeddedMediaOrigins = [
                {
                    serverOrigin: 'http://anyurl.com',
                    embeddedOrigin: 'http://meet.anyurl.com',
                },
            ];
            const permissionsManager = new PermissionsManager('anyfile.json');
            permissionsManager.writeToFile = jest.fn();
            const cb = jest.fn();
            MessageModal.showMessageModal.mockReturnValue(Promise.resolve({response: 2}));
            await permissionsManager.handlePermissionRequest({id: 2}, 'media', cb, {securityOrigin: 'http://meet.anyurl.com'});
            expect(permissionsManager.json['http://anyurl.com'].media.allowed).toBe(true);
            expect(permissionsManager.json['http://meet.anyurl.com']).toBeUndefined();
            expect(localizeMessage).toHaveBeenCalledWith(
                'main.permissionsManager.checkPermission.dialog.message.media',
                '{appName} ({url}) is requesting the "{permission}" permission.',
                {
                    appName: 'Orlu',
                    url: 'http://anyurl.com (via http://meet.anyurl.com)',
                    permission: 'media',
                    externalURL: undefined,
                },
            );
            expect(permissionsManager.writeToFile).toHaveBeenCalled();
            expect(cb).toHaveBeenCalledWith(true);
        });

        it('should allow if dialog is not required', async () => {
            const permissionsManager = new PermissionsManager('anyfile.json');
            const cb = jest.fn();
            await permissionsManager.handlePermissionRequest({id: 2}, 'fullscreen', cb, {requestingUrl: 'http://anyurl.com'});
            expect(cb).toHaveBeenCalledWith(true);
        });

        it('should allow if already confirmed by user', async () => {
            const permissionsManager = new PermissionsManager('anyfile.json');
            permissionsManager.json = {
                'http://anyurl.com': {
                    media: {
                        allowed: true,
                    },
                },
            };
            const cb = jest.fn();
            await permissionsManager.handlePermissionRequest({id: 2}, 'media', cb, {securityOrigin: 'http://anyurl.com'});
            expect(cb).toHaveBeenCalledWith(true);
        });

        it('should deny if set to permanently deny', async () => {
            const permissionsManager = new PermissionsManager('anyfile.json');
            permissionsManager.json = {
                'http://anyurl.com': {
                    media: {
                        alwaysDeny: true,
                    },
                },
            };
            const cb = jest.fn();
            await permissionsManager.handlePermissionRequest({id: 2}, 'media', cb, {securityOrigin: 'http://anyurl.com'});
            expect(cb).toHaveBeenCalledWith(false);
        });

        it('should pop dialog and allow if the user allows, should save to file', async () => {
            const permissionsManager = new PermissionsManager('anyfile.json');
            permissionsManager.writeToFile = jest.fn();
            const cb = jest.fn();
            MessageModal.showMessageModal.mockReturnValue(Promise.resolve({response: 2}));
            await permissionsManager.handlePermissionRequest({id: 2}, 'media', cb, {securityOrigin: 'http://anyurl.com'});
            expect(permissionsManager.json['http://anyurl.com'].media.allowed).toBe(true);
            expect(permissionsManager.writeToFile).toHaveBeenCalled();
            expect(cb).toHaveBeenCalledWith(true);
        });

        it('should treat a permissions file containing null as empty', async () => {
            fs.readFileSync.mockReturnValue('null');
            const permissionsManager = new PermissionsManager('anyfile.json');
            permissionsManager.writeToFile = jest.fn();
            const cb = jest.fn();
            MessageModal.showMessageModal.mockReturnValue(Promise.resolve({response: 2}));
            await permissionsManager.handlePermissionRequest({id: 2}, 'media', cb, {securityOrigin: 'http://anyurl.com'});
            expect(MessageModal.showMessageModal).toHaveBeenCalled();
            expect(permissionsManager.json['http://anyurl.com'].media.allowed).toBe(true);
            expect(cb).toHaveBeenCalledWith(true);
        });

        it('should pop dialog and deny if the user denies', async () => {
            const permissionsManager = new PermissionsManager('anyfile.json');
            permissionsManager.writeToFile = jest.fn();
            const cb = jest.fn();
            MessageModal.showMessageModal.mockReturnValue(Promise.resolve({response: 0}));
            await permissionsManager.handlePermissionRequest({id: 2}, 'media', cb, {securityOrigin: 'http://anyurl.com'});
            expect(permissionsManager.json['http://anyurl.com'].media.allowed).toBe(false);
            expect(permissionsManager.writeToFile).toHaveBeenCalled();
            expect(cb).toHaveBeenCalledWith(false);
        });

        it('should pop dialog and deny permanently if the user chooses', async () => {
            const permissionsManager = new PermissionsManager('anyfile.json');
            permissionsManager.writeToFile = jest.fn();
            const cb = jest.fn();
            MessageModal.showMessageModal.mockReturnValue(Promise.resolve({response: 1}));
            await permissionsManager.handlePermissionRequest({id: 2}, 'media', cb, {securityOrigin: 'http://anyurl.com'});
            expect(permissionsManager.json['http://anyurl.com'].media.allowed).toBe(false);
            expect(permissionsManager.json['http://anyurl.com'].media.alwaysDeny).toBe(true);
            expect(permissionsManager.writeToFile).toHaveBeenCalled();
            expect(cb).toHaveBeenCalledWith(false);
        });

        it('should reveal an existing notification permission dialog when an actual notification arrives', async () => {
            const permissionsManager = new PermissionsManager('anyfile.json');
            permissionsManager.writeToFile = jest.fn();
            WebContentsManager.getViewByWebContentsId.mockReturnValue({id: 'view-2', serverId: 'server-2'});
            const window = MainWindow.get();
            let respond;
            MessageModal.showMessageModal.mockImplementation(() => new Promise((resolve) => {
                respond = resolve;
            }));

            const details = {requestingUrl: 'http://anyurl.com'};
            const preflight = permissionsManager.doPermissionRequest(2, 'notifications', details);
            expect(window.focus).not.toHaveBeenCalled();
            expect(ServerManager.updateCurrentServer).not.toHaveBeenCalled();

            window.isMinimized.mockReturnValue(true);
            window.isVisible.mockReturnValue(false);
            const delivery = permissionsManager.doPermissionRequest(2, 'notifications', details, true);

            expect(window.restore).toHaveBeenCalled();
            expect(window.show).toHaveBeenCalled();
            expect(window.focus).toHaveBeenCalled();
            expect(ServerManager.updateCurrentServer).toHaveBeenCalledWith('server-2');
            expect(MessageModal.showMessageModal).toHaveBeenCalledTimes(1);
            expect(permissionsManager.json['http://anyurl.com']?.notifications).toBeUndefined();

            respond({response: 2});
            expect(await Promise.all([preflight, delivery])).toEqual([true, true]);
            expect(permissionsManager.json['http://anyurl.com'].notifications.allowed).toBe(true);
        });

        it.each([
            [{allowed: true}, true],
            [{allowed: false, alwaysDeny: true}, false],
        ])('should respect an existing notification decision without revealing the window: %j', async (permission, allowed) => {
            const permissionsManager = new PermissionsManager('anyfile.json');
            permissionsManager.json = {'http://anyurl.com': {notifications: permission}};

            expect(await permissionsManager.doPermissionRequest(2, 'notifications', {requestingUrl: 'http://anyurl.com'}, true)).toBe(allowed);
            expect(MainWindow.get().focus).not.toHaveBeenCalled();
            expect(ServerManager.updateCurrentServer).not.toHaveBeenCalled();
            expect(MessageModal.showMessageModal).not.toHaveBeenCalled();
        });

        it('should only pop dialog once upon multiple permission checks', async () => {
            const permissionsManager = new PermissionsManager('anyfile.json');
            permissionsManager.writeToFile = jest.fn();
            const cb = jest.fn();
            MessageModal.showMessageModal.mockReturnValue(Promise.resolve({response: 2}));
            await Promise.all([
                permissionsManager.handlePermissionRequest({id: 2}, 'notifications', cb, {requestingUrl: 'http://anyurl.com'}),
                permissionsManager.handlePermissionRequest({id: 2}, 'notifications', cb, {requestingUrl: 'http://anyurl.com'}),
                permissionsManager.handlePermissionRequest({id: 2}, 'notifications', cb, {requestingUrl: 'http://anyurl.com'}),
            ]);
            expect(MessageModal.showMessageModal).toHaveBeenCalledTimes(1);
        });

        it('should pop a separate dialog for the same permission check from a different server', async () => {
            WebContentsManager.getViewByWebContentsId.mockImplementation((id) => ({id: `view-${id}`, serverId: `server-${id}`}));
            WebContentsManager.getServerURLByViewId.mockReturnValue(new URL('http://anyurl.com'));
            const permissionsManager = new PermissionsManager('anyfile.json');
            permissionsManager.writeToFile = jest.fn();
            const cb = jest.fn();
            MessageModal.showMessageModal.mockReturnValue(Promise.resolve({response: 2}));
            await Promise.all([
                permissionsManager.handlePermissionRequest({id: 2}, 'notifications', cb, {requestingUrl: 'http://anyurl.com'}),
                permissionsManager.handlePermissionRequest({id: 3}, 'notifications', cb, {requestingUrl: 'http://anyurl.com'}),
            ]);
            expect(MessageModal.showMessageModal).toHaveBeenCalledTimes(2);
        });

        it('should still pop dialog for media requests from the servers origin', async () => {
            WebContentsManager.getViewByWebContentsId.mockImplementation((id) => {
                if (id === 2) {
                    return {id: 'view-2'};
                }
                return null;
            });
            WebContentsManager.getServerURLByViewId.mockImplementation((viewId) => {
                if (viewId === 'view-2') {
                    return new URL('http://anyurl.com/subpath');
                }
                return null;
            });
            const permissionsManager = new PermissionsManager('anyfile.json');
            permissionsManager.writeToFile = jest.fn();
            const cb = jest.fn();
            MessageModal.showMessageModal.mockReturnValue(Promise.resolve({response: 2}));
            await permissionsManager.handlePermissionRequest({id: 2}, 'media', cb, {securityOrigin: 'http://anyurl.com'});
            expect(MessageModal.showMessageModal).toHaveBeenCalled();
        });

        it('should pop dialog for external applications', async () => {
            const permissionsManager = new PermissionsManager('anyfile.json');
            permissionsManager.writeToFile = jest.fn();
            const cb = jest.fn();
            MessageModal.showMessageModal.mockReturnValue(Promise.resolve({response: 2}));
            await permissionsManager.handlePermissionRequest({id: 2}, 'openExternal', cb, {requestingUrl: 'http://anyurl.com', externalURL: 'ms-excel://differenturl.com'});
            expect(MessageModal.showMessageModal).toHaveBeenCalled();
        });

        it('PM-U03: should show dialog for fullscreen from an external origin', async () => {
            MessageModal.showMessageModal.mockReturnValue(Promise.resolve({response: 2}));
            const permissionsManager = new PermissionsManager('anyfile.json');
            const cb = jest.fn();
            await permissionsManager.handlePermissionRequest(
                {id: 2},
                'fullscreen',
                cb,
                {requestingUrl: 'http://youtube.com'},
            );
            expect(MessageModal.showMessageModal).toHaveBeenCalled();
            expect(cb).toHaveBeenCalledWith(true);
        });

        it('PM-U04: should deny without crash when main window is null at dialog time', async () => {
            MainWindow.get.mockReturnValue(null);
            const permissionsManager = new PermissionsManager('anyfile.json');
            const cb = jest.fn();
            await permissionsManager.handlePermissionRequest(
                {id: 2},
                'notifications',
                cb,
                {requestingUrl: 'http://anyurl.com'},
            );
            expect(cb).toHaveBeenCalledWith(false);
            expect(MessageModal.showMessageModal).not.toHaveBeenCalled();
        });
    });
});
