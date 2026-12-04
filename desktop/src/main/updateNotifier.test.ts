// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {ipcMain as notMockedIpcMain, app as notMockedApp, autoUpdater as notMockedNativeAutoUpdater, net as notMockedNet, shell as notMockedShell} from 'electron';
import {autoUpdater as notMockedAutoUpdater} from 'electron-updater';

import MessageModal from 'app/mainWindow/modals/messageModal';
import {
    CHECK_FOR_UPDATES,
    DOWNLOAD_UPDATE_MANUALLY,
    UPDATE_AVAILABLE,
    NO_UPDATE_AVAILABLE,
    UPDATE_SHORTCUT_MENU,
} from 'common/communication';
import Config from 'common/config';
import buildConfig from 'common/config/buildConfig';
import {clearUpdateQuarantine} from 'main/appTranslocation';
import NotificationManager from 'main/notifications';

import {UpdateNotifier} from './updateNotifier';

const ipcMain = jest.mocked(notMockedIpcMain);
const app = jest.mocked(notMockedApp) as jest.Mocked<typeof notMockedApp> & {isPackaged: boolean};
const autoUpdater = jest.mocked(notMockedAutoUpdater);
const nativeAutoUpdater = jest.mocked(notMockedNativeAutoUpdater);
const net = jest.mocked(notMockedNet);
const shell = jest.mocked(notMockedShell);

jest.mock('electron', () => ({
    app: {
        getAppPath: jest.fn(() => '/path/to/app'),
        getVersion: jest.fn(() => '5.0.0'),
        name: 'Orlu',
        isPackaged: true,
    },
    ipcMain: {
        on: jest.fn(),
        emit: jest.fn(),
        handle: jest.fn(),
    },
    shell: {
        openExternal: jest.fn(),
    },
    autoUpdater: {
        on: jest.fn(),
    },
    net: {
        fetch: jest.fn(),
    },
}));

jest.mock('electron-updater', () => ({
    autoUpdater: {
        checkForUpdates: jest.fn(),
        quitAndInstall: jest.fn(),
        on: jest.fn(),
        autoDownload: false,
        autoInstallOnAppQuit: false,
    },
}));

jest.mock('main/appTranslocation', () => ({
    clearUpdateQuarantine: jest.fn(),
}));

jest.mock('common/config', () => ({
    canUpgrade: true,
}));

jest.mock('common/config/buildConfig', () => ({
    default: {},
}));

jest.mock('main/notifications', () => ({
    displayRestartToUpgrade: jest.fn(),
}));

jest.mock('main/i18nManager', () => ({
    appDisplayName: jest.fn(() => 'orlu'),
    localizeMessage: jest.fn((key: string, defaultValue: string) => defaultValue),
}));

jest.mock('common/log', () => ({
    Logger: jest.fn().mockImplementation(() => ({
        info: jest.fn(),
        warn: jest.fn(),
        error: jest.fn(),
    })),
}));

jest.mock('main/downloadsManager', () => ({
    removeUpdateBeforeRestart: jest.fn(),
}));

jest.mock('app/mainWindow/modals/messageModal', () => ({
    __esModule: true,
    default: {
        showMessageModal: jest.fn(),
    },
}));

const originalPlatform = process.platform;
const setPlatform = (platform: string) => Object.defineProperty(process, 'platform', {value: platform});

const updaterHandler = (event: string) => {
    const call = autoUpdater.on.mock.calls.filter(([name]) => name === event).pop();
    return call?.[1] as (...args: unknown[]) => void;
};

const nativeHandler = (event: string) => {
    const call = nativeAutoUpdater.on.mock.calls.filter(([name]) => name === event).pop();
    return call?.[1] as () => void;
};

const ipcHandler = (channel: string) => {
    const call = ipcMain.on.mock.calls.filter(([name]) => name === channel).pop();
    return call?.[1] as () => void;
};

// 생성자가 autoUpdater와 ipcMain에 핸들러를 등록한다
const createNotifier = () => new UpdateNotifier();

const flushPromises = async () => {
    for (let i = 0; i < 5; i++) {
        // eslint-disable-next-line no-await-in-loop
        await Promise.resolve();
    }
};

describe('main/updateNotifier', () => {
    beforeEach(() => {
        jest.useFakeTimers();
        setPlatform('win32');
        app.isPackaged = true;
        (Config as {data?: unknown}).data = undefined;
        global.willAppQuit = false;
    });

    afterEach(() => {
        jest.clearAllTimers();
        jest.useRealTimers();
        jest.clearAllMocks();
        setPlatform(originalPlatform);
    });

    describe('constructor', () => {
        it('should register IPC listeners', () => {
            const updateNotifier = new UpdateNotifier();
            expect(updateNotifier).toBeDefined();
            expect(ipcMain.handle).toHaveBeenCalledWith(CHECK_FOR_UPDATES, expect.any(Function));
        });

        it('should check for updates when CHECK_FOR_UPDATES is invoked', () => {
            const updateNotifier = new UpdateNotifier();
            updateNotifier.checkForUpdates = jest.fn();
            const call = ipcMain.handle.mock.calls.filter(([name]) => name === CHECK_FOR_UPDATES).pop();
            (call?.[1] as () => void)();

            expect(updateNotifier.checkForUpdates).toHaveBeenCalledWith(true);
        });
    });

    describe('onUpdateAvailable', () => {
        it('should set version and notify', () => {
            const updateNotifier = new UpdateNotifier();
            updateNotifier.notify = jest.fn();

            updateNotifier.onUpdateAvailable({version: '5.1.0'});

            expect(updateNotifier.versionAvailable).toBe('5.1.0');
            expect(ipcMain.emit).toHaveBeenCalledWith(UPDATE_SHORTCUT_MENU);
            expect(updateNotifier.notify).toHaveBeenCalled();
        });
    });

    describe('notify', () => {
        it('should schedule next notification', () => {
            const updateNotifier = new UpdateNotifier();
            updateNotifier.notifyUpgrade = jest.fn();
            updateNotifier.notify();
            expect(updateNotifier.lastNotification).toBeDefined();
        });

        it('should display restart notification when version is available', () => {
            const updateNotifier = new UpdateNotifier();
            updateNotifier.versionAvailable = '5.1.0';
            updateNotifier.notify();

            expect(ipcMain.emit).toHaveBeenCalledWith(UPDATE_AVAILABLE, null, '5.1.0');
            expect(NotificationManager.displayRestartToUpgrade).toHaveBeenCalledWith('5.1.0', expect.any(Function));
        });
    });

    describe('performUpdateCheck', () => {
        it('should check with electron-updater on packaged windows', async () => {
            autoUpdater.checkForUpdates.mockResolvedValue({isUpdateAvailable: false, updateInfo: {version: '5.0.0'}} as never);
            const updateNotifier = new UpdateNotifier();

            await expect(updateNotifier.performUpdateCheck(true)).resolves.toBeNull();
            expect(autoUpdater.checkForUpdates).toHaveBeenCalled();
        });

        it('should return the new version when an update is available', async () => {
            autoUpdater.checkForUpdates.mockResolvedValue({isUpdateAvailable: true, updateInfo: {version: '6.4.20'}, downloadPromise: Promise.resolve([])} as never);
            const updateNotifier = new UpdateNotifier();

            await expect(updateNotifier.performUpdateCheck(false)).resolves.toEqual({version: '6.4.20'});
        });

        it('should handle a failed download so it does not reach the crash dialog', async () => {
            const downloadPromise = {catch: jest.fn()};
            autoUpdater.checkForUpdates.mockResolvedValue({isUpdateAvailable: true, updateInfo: {version: '6.4.20'}, downloadPromise} as never);
            const updateNotifier = new UpdateNotifier();

            await updateNotifier.performUpdateCheck(false);
            expect(downloadPromise.catch).toHaveBeenCalledWith(expect.any(Function));
        });

        it('should not check on linux', async () => {
            setPlatform('linux');
            const updateNotifier = new UpdateNotifier();

            await expect(updateNotifier.performUpdateCheck(true)).resolves.toBeNull();
            expect(autoUpdater.checkForUpdates).not.toHaveBeenCalled();
        });

        it('should not check when the app is not packaged', async () => {
            app.isPackaged = false;
            const updateNotifier = new UpdateNotifier();

            await expect(updateNotifier.performUpdateCheck(true)).resolves.toBeNull();
            expect(autoUpdater.checkForUpdates).not.toHaveBeenCalled();
        });
    });

    describe('downloaded update', () => {
        it('should show restart notification when the update is downloaded', () => {
            createNotifier();
            updaterHandler('update-downloaded')({version: '6.4.20'});

            expect(ipcMain.emit).toHaveBeenCalledWith(UPDATE_AVAILABLE, null, '6.4.20');
            expect(NotificationManager.displayRestartToUpgrade).toHaveBeenCalledWith('6.4.20', expect.any(Function));
        });

        it('should install when DOWNLOAD_UPDATE_MANUALLY is sent after download', () => {
            createNotifier();
            const install = ipcHandler(DOWNLOAD_UPDATE_MANUALLY);

            install();
            expect(autoUpdater.quitAndInstall).not.toHaveBeenCalled();

            updaterHandler('update-downloaded')({version: '6.4.20'});
            install();
            expect(autoUpdater.quitAndInstall).toHaveBeenCalled();
        });

        it('should mark the app as quitting only once the updater starts quitting', () => {
            createNotifier();
            updaterHandler('update-downloaded')({version: '6.4.20'});

            ipcHandler(DOWNLOAD_UPDATE_MANUALLY)();
            expect(autoUpdater.quitAndInstall).toHaveBeenCalled();

            // 맥에서 Squirrel이 아직 업데이트를 못 받았으면 quitAndInstall은 아무것도 하지 않는다.
            // 그때 종료 중으로 두면 사용자가 창을 닫는 순간 메인 창이 파괴되고, 다시 열 때 앱이 죽는다
            expect(global.willAppQuit).toBe(false);

            nativeHandler('before-quit-for-update')();
            expect(global.willAppQuit).toBe(true);
        });

        it('should clear the quarantine once Squirrel has the mac update', () => {
            setPlatform('darwin');
            createNotifier();

            nativeHandler('update-downloaded')();
            expect(clearUpdateQuarantine).toHaveBeenCalled();
        });

        it('should not install a skipped version on quit', () => {
            (Config as {data?: unknown}).data = {skippedVersions: ['6.4.20']};
            createNotifier();
            updaterHandler('update-downloaded')({version: '6.4.20'});

            expect(autoUpdater.autoInstallOnAppQuit).toBe(false);
            expect(NotificationManager.displayRestartToUpgrade).not.toHaveBeenCalled();
        });

        it('should only log updater errors', () => {
            createNotifier();

            expect(() => updaterHandler('error')(new Error('offline'))).not.toThrow();
            expect(MessageModal.showMessageModal).not.toHaveBeenCalled();
        });
    });

    describe('checkForUpdates', () => {
        it('should return early if updates are disabled', () => {
            (Config as {canUpgrade: boolean}).canUpgrade = false;

            const updateNotifier = new UpdateNotifier();
            const performUpdateCheckSpy = jest.spyOn(updateNotifier, 'performUpdateCheck');
            updateNotifier.checkForUpdates(true);

            expect(performUpdateCheckSpy).not.toHaveBeenCalled();
            (Config as {canUpgrade: boolean}).canUpgrade = true;
        });

        it('should finish a manual check only after its result is shown', async () => {
            const updateNotifier = new UpdateNotifier();
            jest.spyOn(updateNotifier, 'performUpdateCheck').mockImplementation(async () => {
                await flushPromises();
                return null;
            });

            await updateNotifier.checkForUpdates(true);

            expect(MessageModal.showMessageModal).toHaveBeenCalledWith(expect.objectContaining({message: 'You\'re up to date'}), expect.anything());
        });

        it('should finish a manual check that failed', async () => {
            const updateNotifier = new UpdateNotifier();
            jest.spyOn(updateNotifier, 'performUpdateCheck').mockRejectedValue(new Error('offline'));

            await expect(updateNotifier.checkForUpdates(true)).resolves.toBeUndefined();
            expect(MessageModal.showMessageModal).toHaveBeenCalledWith(expect.objectContaining({message: 'Couldn\'t check for updates'}), expect.anything());
        });

        it('should wait for the download before notifying', async () => {
            const updateNotifier = new UpdateNotifier();
            updateNotifier.onUpdateAvailable = jest.fn();
            jest.spyOn(updateNotifier, 'performUpdateCheck').mockResolvedValue({version: '5.1.0'});

            updateNotifier.checkForUpdates(true);
            await flushPromises();

            expect(updateNotifier.performUpdateCheck).toHaveBeenCalledWith(true);
            expect(updateNotifier.onUpdateAvailable).not.toHaveBeenCalled();
        });

        it('should tell the user the update is downloading after a manual check', async () => {
            const updateNotifier = new UpdateNotifier();
            jest.spyOn(updateNotifier, 'performUpdateCheck').mockResolvedValue({version: '6.4.20'});

            updateNotifier.checkForUpdates(true);
            await flushPromises();

            expect(MessageModal.showMessageModal).toHaveBeenCalledWith(expect.objectContaining({message: 'Downloading version {version}'}), expect.objectContaining({priority: true}));
        });

        it('should not show the downloading dialog after an automatic check', async () => {
            const updateNotifier = new UpdateNotifier();
            jest.spyOn(updateNotifier, 'performUpdateCheck').mockResolvedValue({version: '6.4.20'});

            updateNotifier.checkForUpdates(false);
            await flushPromises();

            expect(MessageModal.showMessageModal).not.toHaveBeenCalled();
        });

        it('should show the result of a manual check above the Settings window', async () => {
            const updateNotifier = new UpdateNotifier();
            jest.spyOn(updateNotifier, 'performUpdateCheck').mockResolvedValue(null);

            updateNotifier.checkForUpdates(true);
            await flushPromises();

            expect(MessageModal.showMessageModal).toHaveBeenCalledWith(
                expect.objectContaining({message: 'You\'re up to date'}),
                expect.objectContaining({priority: true, key: expect.any(String)}),
            );
        });

        it('should offer to restart when that version is already downloaded', async () => {
            jest.mocked(MessageModal.showMessageModal).mockResolvedValue({response: 0, checkboxChecked: false});
            const updateNotifier = new UpdateNotifier();
            updaterHandler('update-downloaded')({version: '6.4.20'});
            jest.spyOn(updateNotifier, 'performUpdateCheck').mockResolvedValue({version: '6.4.20'});

            updateNotifier.checkForUpdates(true);
            await flushPromises();

            expect(MessageModal.showMessageModal).toHaveBeenCalledTimes(1);
            expect(MessageModal.showMessageModal).toHaveBeenCalledWith(
                expect.objectContaining({message: 'A new version is ready to install'}),
                expect.objectContaining({priority: true}),
            );
            expect(autoUpdater.quitAndInstall).toHaveBeenCalled();
        });

        it('should emit NO_UPDATE_AVAILABLE when no update is found', async () => {
            const updateNotifier = new UpdateNotifier();
            updateNotifier.displayNoUpgrade = jest.fn();
            jest.spyOn(updateNotifier, 'performUpdateCheck').mockResolvedValue(null);

            updateNotifier.checkForUpdates(true);
            await flushPromises();

            expect(ipcMain.emit).toHaveBeenCalledWith(NO_UPDATE_AVAILABLE);
            expect(updateNotifier.displayNoUpgrade).toHaveBeenCalled();
        });

        it('should tell the user a manual check failed instead of saying it is up to date', async () => {
            autoUpdater.checkForUpdates.mockRejectedValue(new Error('offline'));
            const updateNotifier = new UpdateNotifier();

            updateNotifier.checkForUpdates(true);
            await flushPromises();

            expect(MessageModal.showMessageModal).toHaveBeenCalledTimes(1);
            expect(MessageModal.showMessageModal).toHaveBeenCalledWith(expect.objectContaining({message: 'Couldn\'t check for updates'}), expect.objectContaining({priority: true}));
            expect(ipcMain.emit).toHaveBeenCalledWith(NO_UPDATE_AVAILABLE);
        });

        it('should only log when an automatic check fails', async () => {
            autoUpdater.checkForUpdates.mockRejectedValue(new Error('offline'));
            const updateNotifier = new UpdateNotifier();
            const checkForUpdatesSpy = jest.spyOn(updateNotifier, 'checkForUpdates');

            updateNotifier.checkForUpdates(false);
            await flushPromises();
            expect(MessageModal.showMessageModal).not.toHaveBeenCalled();

            jest.advanceTimersByTime(21600000 - 1);
            expect(checkForUpdatesSpy).toHaveBeenCalledTimes(1);
            jest.advanceTimersByTime(1);
            expect(checkForUpdatesSpy).toHaveBeenCalledTimes(2);
        });
    });

    describe('Microsoft Store', () => {
        const storeConfig = buildConfig as {windowsStoreCatalogURL?: string; windowsStoreUpdateURL?: string};
        const catalog = (version: string) => `{"Products":[{"DisplaySkuAvailabilities":[{"Sku":{"Properties":{"Packages":[{"PackageFullName":"382522C2.394311F16B9AD_${version}.0_x64__2we76w396e090"}]}}}]}]}`;
        const respond = (body: string, status = 200) => net.fetch.mockResolvedValue({ok: status === 200, status, text: async () => body} as never);

        beforeEach(() => {
            Object.defineProperty(process, 'windowsStore', {value: true, configurable: true});
            storeConfig.windowsStoreCatalogURL = 'https://catalog.test/products';
            storeConfig.windowsStoreUpdateURL = 'ms-windows-store://pdp/?productid=TEST';
        });

        afterEach(() => {
            delete (process as {windowsStore?: boolean}).windowsStore;
            delete storeConfig.windowsStoreCatalogURL;
            delete storeConfig.windowsStoreUpdateURL;
        });

        it('should report the version published in the Store instead of using electron-updater', async () => {
            respond(catalog('6.4.87'));

            await expect(new UpdateNotifier().performUpdateCheck(false)).resolves.toEqual({version: '6.4.87'});
            expect(net.fetch).toHaveBeenCalledWith('https://catalog.test/products');
            expect(autoUpdater.checkForUpdates).not.toHaveBeenCalled();
        });

        it('should report nothing when the Store has the running version', async () => {
            app.getVersion.mockReturnValueOnce('6.4.87');
            respond(catalog('6.4.87'));

            await expect(new UpdateNotifier().performUpdateCheck(false)).resolves.toBeNull();
        });

        it('should fail the check when the catalog cannot be read', async () => {
            respond('', 503);

            await expect(new UpdateNotifier().performUpdateCheck(true)).rejects.toThrow('503');
        });

        it('should notify right away and open the Store when the notification is clicked', async () => {
            respond(catalog('6.4.87'));
            const updateNotifier = new UpdateNotifier();

            updateNotifier.checkForUpdates(false);
            await flushPromises();
            await flushPromises();

            expect(ipcMain.emit).toHaveBeenCalledWith(UPDATE_AVAILABLE, null, '6.4.87');
            expect(NotificationManager.displayRestartToUpgrade).toHaveBeenCalledWith('6.4.87', expect.any(Function));

            const onClick = jest.mocked(NotificationManager.displayRestartToUpgrade).mock.calls[0][1];
            onClick();
            expect(shell.openExternal).toHaveBeenCalledWith('ms-windows-store://pdp/?productid=TEST');
            expect(autoUpdater.quitAndInstall).not.toHaveBeenCalled();
        });

        it('should not notify about a version the user skipped', async () => {
            (Config as {data?: unknown}).data = {skippedVersions: ['6.4.87']};
            respond(catalog('6.4.87'));
            const updateNotifier = new UpdateNotifier();

            updateNotifier.checkForUpdates(false);
            await flushPromises();
            await flushPromises();

            expect(ipcMain.emit).not.toHaveBeenCalledWith(UPDATE_AVAILABLE, null, '6.4.87');
            expect(NotificationManager.displayRestartToUpgrade).not.toHaveBeenCalled();
        });
    });
});
