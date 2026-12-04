// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {app, autoUpdater as nativeAutoUpdater, ipcMain, net} from 'electron';
import {autoUpdater} from 'electron-updater';
import semver from 'semver';

import MessageModal from 'app/mainWindow/modals/messageModal';
import {
    UPDATE_AVAILABLE,
    CHECK_FOR_UPDATES,
    UPDATE_SHORTCUT_MENU,
    NO_UPDATE_AVAILABLE,
    OPEN_WINDOWS_STORE,
    DOWNLOAD_UPDATE_MANUALLY,
    OPEN_UPDATE_GUIDE,
    OPEN_LINUX_GITHUB_RELEASE,
    GET_IS_MAC_APP_STORE,
    OPEN_MAC_APP_STORE,
    SKIP_VERSION,
} from 'common/communication';
import Config from 'common/config';
import buildConfig from 'common/config/buildConfig';
import {ModalConstants} from 'common/constants';
import {Logger} from 'common/log';
import {clearUpdateQuarantine} from 'main/appTranslocation';
import downloadsManager from 'main/downloadsManager';
import {appDisplayName, localizeMessage} from 'main/i18nManager';
import NotificationManager from 'main/notifications';
import {openExternalSafely} from 'main/utils';

const NEXT_NOTIFY = 86400000; // 24 hours
const NEXT_CHECK = 21600000; // 6 hours

const log = new Logger('UpdateNotifier');

// 설정 창도 우선 모달이라, 결과 창도 우선으로 띄워야 설정 창 뒤에 숨지 않는다. 같은 결과는 여러 번 눌러도 한 번만 뜬다
const checkResultModal = (result: string) => ({priority: true, key: `${ModalConstants.MESSAGE_MODAL}-updateCheck-${result}`});

interface UpdateInfo {
    version: string;
}

export class UpdateNotifier {
    lastNotification?: NodeJS.Timeout;
    lastCheck?: NodeJS.Timeout;
    versionAvailable?: string;
    downloadedVersion?: string;

    constructor() {
        // 설정 창 버튼이 확인이 끝날 때까지 로딩 아이콘을 보이도록 끝을 기다릴 수 있게 한다
        ipcMain.handle(CHECK_FOR_UPDATES, () => this.checkForUpdates(true));
        ipcMain.on(OPEN_WINDOWS_STORE, this.openWindowsStore);
        ipcMain.on(DOWNLOAD_UPDATE_MANUALLY, this.installUpdate);
        ipcMain.on(OPEN_UPDATE_GUIDE, this.openUpdateGuide);
        ipcMain.on(OPEN_LINUX_GITHUB_RELEASE, this.openLinuxGitHubRelease);
        ipcMain.handle(GET_IS_MAC_APP_STORE, () => this.isMacAppStore());
        ipcMain.on(OPEN_MAC_APP_STORE, this.openMacAppStore);
        ipcMain.on(SKIP_VERSION, this.skipVersion);

        if (this.isSupported()) {
            autoUpdater.autoDownload = true;
            autoUpdater.autoInstallOnAppQuit = true;
            autoUpdater.on('update-downloaded', this.onUpdateDownloaded);
            autoUpdater.on('error', this.onUpdaterError);

            // 맥은 before-quit보다 창 닫기가 먼저라, 종료 중으로 표시해야 메인 창이 닫기를 막지 않는다.
            // 실제로 종료할 때만 표시한다. 미리 표시하면 설치가 안 될 때 메인 창만 파괴되고 앱은 남는다
            nativeAutoUpdater.on('before-quit-for-update', () => {
                global.willAppQuit = true;
            });

            // Squirrel이 업데이트를 받아 풀고 ShipIt을 띄운 뒤에 온다. 설치는 앱이 종료된 뒤라 지금 지우면 된다
            if (process.platform === 'darwin') {
                nativeAutoUpdater.on('update-downloaded', clearUpdateQuarantine);
            }
        }
    }

    private isSupported = (): boolean => {
        // Store(MSIX)로 설치한 앱은 Store가 업데이트한다
        return app.isPackaged && !this.isMacAppStore() && !process.windowsStore && (process.platform === 'win32' || process.platform === 'darwin');
    };

    private onUpdateDownloaded = (info: UpdateInfo): void => {
        this.downloadedVersion = info.version;
        if ((Config.data?.skippedVersions || []).includes(info.version)) {
            autoUpdater.autoInstallOnAppQuit = false;
            log.info('Version is skipped, not installing', {version: info.version});
            return;
        }
        autoUpdater.autoInstallOnAppQuit = true;
        this.onUpdateAvailable(info);
    };

    private onUpdaterError = (error: Error): void => {
        log.warn('Auto updater error', {error});
    };

    private installUpdate = (): void => {
        if (!this.downloadedVersion) {
            log.warn('Update is not downloaded yet');
            return;
        }
        downloadsManager.removeUpdateBeforeRestart();
        autoUpdater.quitAndInstall();
    };

    onUpdateAvailable = (info: UpdateInfo): void => {
        this.versionAvailable = info.version;
        ipcMain.emit(UPDATE_SHORTCUT_MENU);
        log.info('New version available:', info.version);
        this.notify();
    };

    notify = (): void => {
        if (this.lastNotification) {
            clearTimeout(this.lastNotification);
        }
        this.lastNotification = setTimeout(this.notify, NEXT_NOTIFY);
        if (this.versionAvailable) {
            this.notifyUpgrade();
        }
    };

    notifyUpgrade = (): void => {
        ipcMain.emit(UPDATE_AVAILABLE, null, this.versionAvailable);
        NotificationManager.displayRestartToUpgrade(this.versionAvailable || 'unknown', process.windowsStore ? this.openWindowsStore : this.installUpdate);
    };

    displayNoUpgrade = (): void => {
        const version = app.getVersion();
        ipcMain.emit(NO_UPDATE_AVAILABLE);
        MessageModal.showMessageModal({
            title: appDisplayName(),
            message: localizeMessage('main.autoUpdater.noUpdate.message', 'You\'re up to date'),
            type: 'info',
            buttons: [localizeMessage('label.ok', 'OK')],
            detail: localizeMessage('main.autoUpdater.noUpdate.detail', 'You are using the latest version of the {appName} Desktop App (version {version}). You\'ll be notified when a new version is available to install.', {appName: appDisplayName(), version}),
        }, checkResultModal('noUpdate'));
    };

    displayDownloading = (version: string): void => {
        MessageModal.showMessageModal({
            title: appDisplayName(),
            message: localizeMessage('main.autoUpdater.downloading.message', 'Downloading version {version}', {version}),
            type: 'info',
            buttons: [localizeMessage('label.ok', 'OK')],
            detail: localizeMessage('main.autoUpdater.downloading.detail', 'You\'ll be notified when it\'s ready to install.'),
        }, checkResultModal('downloading'));
    };

    displayReadyToInstall = (): void => {
        MessageModal.showMessageModal({
            title: appDisplayName(),
            message: localizeMessage('main.autoUpdater.update.dialog.message', 'A new version is ready to install'),
            type: 'info',
            buttons: [
                localizeMessage('main.autoUpdater.update.dialog.button.restartAndUpdate', 'Restart and Update'),
                localizeMessage('main.autoUpdater.update.dialog.button.remindMeLater', 'Remind Me Later'),
            ],
            defaultId: 0,
            cancelId: 1,
            detail: localizeMessage('main.autoUpdater.update.dialog.detail', 'Restart now to install the new version of the {appName} Desktop App.', {appName: appDisplayName()}),
        }, checkResultModal('readyToInstall')).then(({response}) => {
            if (response === 0) {
                this.installUpdate();
            }
        });
    };

    displayCheckFailed = (): void => {
        MessageModal.showMessageModal({
            title: appDisplayName(),
            message: localizeMessage('main.autoUpdater.checkFailed.message', 'Couldn\'t check for updates'),
            type: 'warning',
            buttons: [localizeMessage('label.ok', 'OK')],
            detail: localizeMessage('main.autoUpdater.checkFailed.detail', 'Check your network connection and try again.'),
        }, checkResultModal('checkFailed'));
    };

    checkForUpdates = (manually: boolean): Promise<void> => {
        if (!Config.canUpgrade) {
            log.info('update checks are disabled');
            return Promise.resolve();
        }
        if (this.lastCheck) {
            clearTimeout(this.lastCheck);
        }
        let check = Promise.resolve();
        if (!this.lastNotification || manually) {
            check = this.performUpdateCheck(manually).then((updateInfo) => {
                if (updateInfo && process.windowsStore) {
                    // Store가 받아 설치하므로 받기를 기다리지 않고 바로 알린다
                    if (!(Config.data?.skippedVersions || []).includes(updateInfo.version)) {
                        this.onUpdateAvailable(updateInfo);
                    }
                } else if (updateInfo) {
                    // 알림은 받기가 끝난 뒤 update-downloaded에서 띄운다
                    log.info('New version found, downloading', {version: updateInfo.version});
                    if (manually && updateInfo.version === this.downloadedVersion) {
                        this.displayReadyToInstall();
                    } else if (manually) {
                        this.displayDownloading(updateInfo.version);
                    }
                } else {
                    ipcMain.emit(NO_UPDATE_AVAILABLE);
                    if (manually) {
                        this.displayNoUpgrade();
                    }
                }
            }).catch((reason) => {
                ipcMain.emit(NO_UPDATE_AVAILABLE);
                log.error('Failed to check for updates:', {reason});
                if (manually) {
                    this.displayCheckFailed();
                }
            });
            this.lastCheck = setTimeout(() => this.checkForUpdates(false), NEXT_CHECK);
        }
        return check;
    };

    performUpdateCheck = async (manually: boolean): Promise<UpdateInfo | null> => {
        log.info('Checking for updates', {manually});

        if (process.windowsStore) {
            return this.checkWindowsStore();
        }

        if (!this.isSupported()) {
            log.info('Auto update is not supported here, skipping update check');
            return null;
        }

        const result = await autoUpdater.checkForUpdates();

        // 받기 실패는 'error' 이벤트로 남는다. 여기서 받지 않으면 미처리 rejection이라 오류 창이 뜬다
        result?.downloadPromise?.catch((error) => log.warn('Update download failed', {error}));
        return result?.isUpdateAvailable ? {version: result.updateInfo.version} : null;
    };

    // Store 앱은 Store가 설치하니, Store에 게시된 버전이 더 높은지만 본다
    private checkWindowsStore = async (): Promise<UpdateInfo | null> => {
        if (!buildConfig.windowsStoreCatalogURL) {
            return null;
        }

        // shortcut: 문서화되지 않은 카탈로그 API다. 응답이 바뀌면 버전을 못 찾아 알림만 안 뜬다. 깨지면 StoreContext(WinRT)로 바꾼다
        const response = await net.fetch(buildConfig.windowsStoreCatalogURL);
        if (!response.ok) {
            throw new Error(`Store catalog responded with ${response.status}`);
        }
        const versions = [...(await response.text()).matchAll(/"PackageFullName":"[^"_]+_(\d+\.\d+\.\d+)\.\d+_/g)].map((match) => match[1]);
        const latest = versions.sort(semver.rcompare)[0];
        return latest && semver.gt(latest, app.getVersion()) ? {version: latest} : null;
    };

    private openWindowsStore = (): void => {
        if (process.platform === 'win32' && buildConfig.windowsStoreUpdateURL) {
            openExternalSafely(buildConfig.windowsStoreUpdateURL);
        }
    };

    private openMacAppStore = (): void => {
        if (process.platform === 'darwin' && buildConfig.macAppStoreUpdateURL) {
            openExternalSafely(buildConfig.macAppStoreUpdateURL);
        }
    };

    private openUpdateGuide = (): void => {
        if (process.platform === 'linux' && buildConfig.linuxUpdateURL) {
            openExternalSafely(buildConfig.linuxUpdateURL);
        }
    };

    private openLinuxGitHubRelease = (): void => {
        if (!this.versionAvailable) {
            log.warn('No version available for GitHub release');
            return;
        }
        if (process.platform === 'linux' && buildConfig.linuxGitHubReleaseURL) {
            const version = this.versionAvailable;
            const releaseURL = `${buildConfig.linuxGitHubReleaseURL}/v${version}`;
            openExternalSafely(releaseURL);
        }
    };

    private isMacAppStore = (): boolean => {
        // eslint-disable-next-line no-undef
        // eslint-disable-next-line @typescript-eslint/ban-ts-comment
        // @ts-ignore
        return Boolean(__IS_MAC_APP_STORE__);
    };

    private skipVersion = (): void => {
        if (!this.versionAvailable) {
            log.warn('No version available to skip');
            return;
        }

        const versionToSkip = this.versionAvailable;
        const skippedVersions = Config.data?.skippedVersions || [];

        if (skippedVersions.includes(versionToSkip)) {
            log.info('Version already skipped', {version: versionToSkip});
        } else {
            const updatedSkippedVersions = [...skippedVersions, versionToSkip];
            Config.set('skippedVersions', updatedSkippedVersions);
        }

        this.versionAvailable = undefined;
        autoUpdater.autoInstallOnAppQuit = false;
        if (this.lastNotification) {
            clearTimeout(this.lastNotification);
            this.lastNotification = undefined;
        }

        downloadsManager.removeUpdateBeforeRestart();
        ipcMain.emit(NO_UPDATE_AVAILABLE);
        log.info('Version skipped', {version: versionToSkip});
    };
}

const updateNotifier = new UpdateNotifier();
export default updateNotifier;
