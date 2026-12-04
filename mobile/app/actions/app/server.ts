// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {doPing} from '@actions/remote/general';
import {fetchConfigAndLicense, type ConfigAndLicenseRequest} from '@actions/remote/systems';
import LocalConfig from '@assets/config.json';
import DatabaseManager from '@database/manager';
import {getPreauthSecret} from '@init/credentials';
import SecurityManager from '@managers/security_manager';
import WebsocketManager from '@managers/websocket_manager';
import {getServer, getServerByIdentifier} from '@queries/app/servers';
import {logError} from '@utils/log';
import {canReceiveNotifications} from '@utils/push_proxy';
import {alertServerAlreadyConnected, alertServerError} from '@utils/server';

import type ServersModel from '@typings/database/models/app/servers';
import type {IntlShape} from 'react-intl';

// 앱 이름을 오를루로 바꾸기 전의 기본 서버 이름
const LEGACY_DEFAULT_SERVER_NAME = 'orlu';

// 예전 기본 이름으로 저장된 서버를 새 기본 이름으로 바꿔 "orlu 정보" 같은 표시를 없앤다
export async function renameLegacyDefaultServers(servers: ServersModel[]) {
    await Promise.all(servers.
        filter((server) => server.displayName === LEGACY_DEFAULT_SERVER_NAME).
        map((server) => DatabaseManager.updateServerDisplayName(server.url, LocalConfig.DefaultServerName)));
}

export async function switchToServer(serverUrl: string, callback?: () => void) {
    const server = await getServer(serverUrl);
    if (!server) {
        logError(`Switch to Server with url ${serverUrl} not found`);
        callback?.();
        return;
    }
    if (server.lastActiveAt) {
        const isJailbroken = await SecurityManager.isDeviceJailbroken(server.url);
        if (isJailbroken) {
            callback?.();
            return;
        }

        const authenticated = await SecurityManager.authenticateWithBiometricsIfNeeded(server.url);
        if (authenticated) {
            DatabaseManager.setActiveServerDatabase(server.url, {
                skipJailbreakCheck: true,
                skipBiometricCheck: true,
                forceSwitch: false,
            });
            WebsocketManager.initializeClient(server.url, 'Server Switch');
        }
    }
    callback?.();
}

export async function switchToServerAndLogin(serverUrl: string, intl: IntlShape, callback: (data?: ConfigAndLicenseRequest) => void) {
    const server = await getServer(serverUrl);
    if (!server) {
        logError(`Switch to Server with url ${serverUrl} not found`);
        return;
    }

    // Retrieve pre-auth secret from keychain if it exists
    const preauthSecret = await getPreauthSecret(server.url);

    const result = await doPing(server.url, true, 5000, preauthSecret);
    if (result.error) {
        alertServerError(intl, result.error);
        callback();
        return;
    }

    const data = await fetchConfigAndLicense(server.url, true);
    if (data.error) {
        alertServerError(intl, data.error);
        callback?.();
        return;
    }

    const existingServer = await getServerByIdentifier(data.config!.DiagnosticId);
    if (existingServer && existingServer.lastActiveAt > 0) {
        alertServerAlreadyConnected(intl);
        callback?.();
        return;
    }

    if (data.config?.MobileJailbreakProtection === 'true') {
        const isJailbroken = await SecurityManager.isDeviceJailbroken(server.url);
        if (isJailbroken) {
            callback?.();
            return;
        }
    }

    let authenticated = true;
    if (data.config?.MobileEnableBiometrics === 'true') {
        authenticated = await SecurityManager.authenticateWithBiometrics(server.url, data.config?.SiteName);
    }

    if (authenticated) {
        canReceiveNotifications(server.url, result.canReceiveNotifications as string, intl);

        // Login/SSO resolve the pre-auth secret from the keychain by serverUrl.
        callback(data);
        return;
    }

    callback();
}
