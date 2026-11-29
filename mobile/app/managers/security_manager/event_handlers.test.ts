// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {isRootedExperimentalAsync} from 'expo-device';
import {type AppStateStatus} from 'react-native';

import TestHelper from '@test/test_helper';
import * as alerts from '@utils/alerts';
import {toMilliseconds} from '@utils/datetime';

import SecurityManager from './index';

jest.mock('@orlu/react-native-emm', () => ({
    AuthenticationOutcome: {
        Failed: 'E_AUTH_FAILED',
        Cancelled: 'E_CANCELLED',
        Indeterminate: 'E_INDETERMINATE',
    },
    isDeviceSecured: jest.fn(),
    authenticate: jest.fn(),
    openSecuritySettings: jest.fn(),
    exitApp: jest.fn(),
    enableBlurScreen: jest.fn(),
    applyBlurEffect: jest.fn(),
    removeBlurEffect: jest.fn(),
    addListener: jest.fn(),
    setAppGroupId: jest.fn(),
    getManagedConfig: jest.fn(() => ({})),
}));

jest.mock('expo-device', () => ({
    isRootedExperimentalAsync: jest.fn(),
}));
jest.mock('@actions/local/session', () => ({terminateSession: jest.fn(() => Promise.resolve())}));
jest.mock('@actions/local/user', () => ({getCurrentUserLocale: jest.fn(() => Promise.resolve('en'))}));
jest.mock('@actions/remote/session', () => ({
    logout: jest.fn(() => Promise.resolve()),
}));
jest.mock('@utils/log', () => ({
    logError: jest.fn(),
    logDebug: jest.fn(),
}));
jest.mock('@utils/datetime', () => ({toMilliseconds: jest.fn(() => 25000)}));
jest.mock('@init/credentials', () => ({getServerCredentials: jest.fn().mockResolvedValue({token: 'token'})}));
jest.mock('@database/manager', () => ({
    getActiveServerUrl: jest.fn(),
    getServerDatabaseAndOperator: jest.fn(),
}));

describe('SecurityManager - Event Handlers', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        SecurityManager.initialized = false;
        SecurityManager.serverConfig = {};
        SecurityManager.activeServer = undefined;
        SecurityManager.isCheckingBiometrics = false;
        SecurityManager.backgroundSince = 0;

        // These resolve only when an alert button is pressed, which would hang.
        jest.spyOn(alerts, 'showNotSecuredAlert').mockResolvedValue(undefined);
        jest.spyOn(alerts, 'showBiometricFailureAlert').mockResolvedValue(undefined);
        jest.spyOn(alerts, 'showAuthenticationInterruptedAlert').mockResolvedValue('dismiss');
    });

    describe('onAppStateChange', () => {
        test('should handle app state changes', async () => {
            await SecurityManager.addServer('server-8', {MobileEnableBiometrics: 'true'} as SecurityClientConfig);
            await SecurityManager.setActiveServer({serverUrl: 'server-8'});
            await SecurityManager.onAppStateChange('background' as AppStateStatus);
            expect(SecurityManager.backgroundSince).toBeGreaterThan(0);
            await SecurityManager.onAppStateChange('active' as AppStateStatus);
            expect(SecurityManager.backgroundSince).toBe(0);
        });

        test('should call biometric authentication app state changes', async () => {
            const authenticateWithBiometrics = jest.spyOn(SecurityManager, 'authenticateWithBiometrics');
            jest.mocked(isRootedExperimentalAsync).mockResolvedValue(false);
            await SecurityManager.addServer('server-8', {MobileEnableBiometrics: 'true'} as SecurityClientConfig);
            await SecurityManager.setActiveServer({serverUrl: 'server-8'});
            SecurityManager.onAppStateChange('background' as AppStateStatus);
            SecurityManager.backgroundSince = Date.now() - toMilliseconds({minutes: 5, seconds: 1});
            SecurityManager.onAppStateChange('active' as AppStateStatus);
            await TestHelper.wait(300);
            expect(authenticateWithBiometrics).toHaveBeenCalledWith('server-8');
        });
    });

    describe('onConfigChanged', () => {
        const serverUrl1 = 'https://test1.server.com';
        const serverUrl2 = 'https://test2.server.com';
        const mockConfig = {
            SiteName: 'Updated Server',
            MobileEnableBiometrics: 'true',
            MobileJailbreakProtection: 'true',
            MobilePreventScreenCapture: 'true',
        } as SecurityClientConfig;

        beforeEach(async () => {
            await SecurityManager.addServer(serverUrl1, {SiteName: 'Test Server 1'} as SecurityClientConfig);
            await SecurityManager.addServer(serverUrl2, {SiteName: 'Test Server 2'} as SecurityClientConfig);
        });

        afterEach(() => {
            SecurityManager.cleanup();
        });

        test('should update server config when config changes', async () => {
            await SecurityManager.onConfigChanged({serverUrl: serverUrl1, config: mockConfig});

            const config = SecurityManager.getServerConfig(serverUrl1);
            expect(config?.siteName).toBe('Updated Server');
            expect(config?.Biometrics).toBe(true);
            expect(config?.JailbreakProtection).toBe(true);
            expect(config?.PreventScreenCapture).toBe(true);
        });

        test('should preserve existing config fields when updating', async () => {
            await SecurityManager.addServer(serverUrl1, {} as SecurityClientConfig, true);
            SecurityManager.serverConfig[serverUrl1].lastAccessed = 12345;

            await SecurityManager.onConfigChanged({serverUrl: serverUrl1, config: mockConfig});

            const config = SecurityManager.getServerConfig(serverUrl1);
            expect(config?.lastAccessed).toBe(12345);
            expect(config?.authenticated).toBe(true);
        });

        test('should apply screen capture policy only for the active server', async () => {
            await SecurityManager.setActiveServer({serverUrl: serverUrl1, options: {skipJailbreakCheck: true, skipBiometricCheck: true}});
            const setScreenCaptureSpy = jest.spyOn(SecurityManager, 'setScreenCapturePolicy');

            await SecurityManager.onConfigChanged({serverUrl: serverUrl2, config: mockConfig});
            expect(setScreenCaptureSpy).not.toHaveBeenCalled();

            await SecurityManager.onConfigChanged({serverUrl: serverUrl1, config: mockConfig});
            expect(setScreenCaptureSpy).toHaveBeenCalledWith(serverUrl1);
            setScreenCaptureSpy.mockRestore();
        });
    });
});
