// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {shell, app, clipboard, type MenuItemConstructorOptions} from 'electron';
import {transports} from 'electron-log';

import Config from 'common/config';
import {Logger} from 'common/log';
import ServerManager from 'common/servers/serverManager';
import Diagnostics from 'main/diagnostics';
import {localizeMessage} from 'main/i18nManager';
import UpdateManager from 'main/updateNotifier';

const log = new Logger('Help');

export default function createHelpMenu(): MenuItemConstructorOptions {
    const submenu: MenuItemConstructorOptions[] = [];
    if (Config.canUpgrade) {
        submenu.push({
            label: localizeMessage('main.menus.app.help.checkForUpdates', 'Check for Updates'),
            click() {
                UpdateManager.checkForUpdates(true);
            },
        });
        submenu.push({type: 'separator'});
    }

    submenu.push({
        id: 'Show logs',
        label: localizeMessage('main.menus.app.help.ShowLogs', 'Show logs'),
        click() {
            shell.showItemInFolder(transports.file.getFile().path);
        },
    });

    submenu.push({
        id: 'diagnostics',
        label: localizeMessage('main.menus.app.help.RunDiagnostics', 'Run diagnostics'),
        click() {
            Diagnostics.run();
        },
    });

    submenu.push({type: 'separator'});

    const version = localizeMessage('main.menus.app.help.versionString.desktop', 'Desktop App Version {version}{commit}', {
        version: app.getVersion(),
        // eslint-disable-next-line no-undef
        // eslint-disable-next-line @typescript-eslint/ban-ts-comment
        // @ts-ignore
        commit: __HASH_VERSION__ ? localizeMessage('main.menus.app.help.commitString', ' commit: {hashVersion}', {hashVersion: __HASH_VERSION__}) : '',
    });
    submenu.push({
        label: version,
        click() {
            clipboard.writeText(version).catch((err) => {
                log.error('Failed to copy the version', {err});
            });
        },
    });

    ServerManager.getOrderedServers().forEach((server) => {
        submenu.push({
            label: server.name,
            enabled: false,
        });
        const version = ServerManager.getRemoteInfo(server.id)?.serverVersion;
        const versionLabel = localizeMessage('main.menus.app.help.versionString.server', 'Server Version {version}', {
            name: server.name,
            version: version ?? localizeMessage('main.menus.app.help.versionString.server.unavailable', 'Unavailable'),
        });
        submenu.push({
            label: `    ${versionLabel}`,
            enabled: version !== undefined,
            click() {
                if (version) {
                    clipboard.writeText(versionLabel).catch((err) => {
                        log.error('Failed to copy the server version', {err});
                    });
                }
            },
        });
    });

    return {id: 'help', label: localizeMessage('main.menus.app.help', 'Hel&p'), submenu};
}
