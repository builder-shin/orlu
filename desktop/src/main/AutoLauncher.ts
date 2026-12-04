// Copyright (c) 2015-2016 Yuya Ochiai
// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import AutoLaunch from 'auto-launch';
import {app} from 'electron';
import isDev from 'electron-is-dev';

import {Logger} from 'common/log';

const log = new Logger('AutoLauncher');

type Launcher = Pick<AutoLaunch, 'isEnabled' | 'enable' | 'disable'>;

// 맥에서 auto-launch는 AppleScript로 로그인 항목을 건드려 System Events 제어 권한을 묻는다. Electron API는 묻지 않는다
const macLoginItem: Launcher = {
    isEnabled: async () => {
        const {openAtLogin, status} = app.getLoginItemSettings();

        // requires-approval은 사용자가 시스템 설정에서 끈 상태다. 켜진 것으로 보고 다시 등록하지 않는다
        return openAtLogin || status === 'requires-approval';
    },
    enable: async () => app.setLoginItemSettings({openAtLogin: true}),
    disable: async () => app.setLoginItemSettings({openAtLogin: false}),
};

export class AutoLauncher {
    appLauncher: Launcher;

    constructor() {
        this.appLauncher = process.platform === 'darwin' ? macLoginItem : new AutoLaunch({
            name: app.name,
            isHidden: true,
        });
    }

    async upgradeAutoLaunch() {
        if (process.platform === 'darwin') {
            return;
        }
        const appLauncher = new AutoLaunch({
            name: app.name,
        });
        const enabled = await appLauncher.isEnabled();
        if (enabled) {
            await appLauncher.enable();
        }
    }

    isEnabled() {
        return this.appLauncher.isEnabled();
    }

    async enable() {
        if (isDev) {
            log.warn('In development mode, autostart config never effects');
            return Promise.resolve(null);
        }
        const enabled = await this.isEnabled();
        if (!enabled) {
            return this.appLauncher.enable();
        }
        return Promise.resolve(null);
    }

    async disable() {
        if (isDev) {
            log.warn('In development mode, autostart config never effects');
            return Promise.resolve(null);
        }
        const enabled = await this.isEnabled();
        if (enabled) {
            return this.appLauncher.disable();
        }
        return Promise.resolve(null);
    }
}

const autoLauncher = new AutoLauncher();
export default autoLauncher;
