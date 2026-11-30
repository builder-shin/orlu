// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import CookieManager from '@preeternal/react-native-cookie-manager';
import {AppState, DeviceEventEmitter, Platform} from 'react-native';
import * as Keychain from 'react-native-keychain';

import {removePushSigningKey} from '@actions/app/global';
import {attachAuditEventErrorReason} from '@actions/local/ephemeral_mode/audit_queue';
import {cancelAllSessionNotifications} from '@actions/local/session';
import {finishRecoveredDeletion} from '@actions/remote/account_deletion';
import {flushAuditQueue} from '@actions/remote/ephemeral_mode';
import {logout, scheduleSessionNotification} from '@actions/remote/session';
import {Events} from '@constants';
import DatabaseManager from '@database/manager';
import {getAllServerCredentials, getStoredServerToken, removeServerCredentials} from '@init/credentials';
import * as receiptStore from '@init/deletion_receipts';
import {determineRouteFromLaunchProps} from '@init/launch';
import PushNotifications from '@init/push_notifications';
import EphemeralModeManager from '@managers/ephemeral_mode_manager';
import NetworkManager from '@managers/network_manager';
import SecurityManager from '@managers/security_manager';
import SessionAttributesManager from '@managers/session_attributes_manager';
import WebsocketManager from '@managers/websocket_manager';
import {queryGlobalValue} from '@queries/app/global';
import {getAllServers, getServerDisplayName} from '@queries/app/servers';
import TestHelper from '@test/test_helper';
import {deleteFileCache, deleteFileCacheByDir} from '@utils/file';
import {isMainActivity} from '@utils/helpers';

import {SessionManagerSingleton as SessionManagerClass} from './session_manager';

import type {Query} from '@nozbe/watermelondb';
import type GlobalModel from '@typings/database/models/app/global';

jest.mock('@preeternal/react-native-cookie-manager', () => ({
    get: jest.fn(),
    clearByName: jest.fn(),
    flush: jest.fn(),
}));
jest.mock('expo-image');
jest.mock('@actions/app/global');
jest.mock('@actions/remote/session');
jest.mock('@database/manager', () => ({
    getActiveServerUrl: jest.fn(),
    getActiveServerDisplayName: jest.fn(),
    destroyServerDatabase: jest.fn(),
    deleteServerDatabase: jest.fn(),
    serverDatabases: {},
}));
jest.mock('@i18n');
jest.mock('@actions/local/session', () => {
    const actual = jest.requireActual('@actions/local/session');
    return {
        ...actual,
        cancelAllSessionNotifications: jest.fn(),
    };
});
jest.mock('@actions/local/ephemeral_mode/audit_queue', () => ({
    attachAuditEventErrorReason: jest.fn(),
}));
jest.mock('@actions/remote/ephemeral_mode', () => ({
    flushAuditQueue: jest.fn(),
}));
jest.mock('@init/credentials');
jest.mock('@init/launch');
jest.mock('@init/push_notifications');
jest.mock('@managers/network_manager');
jest.mock('@managers/ephemeral_mode_manager');
jest.mock('@managers/security_manager');
jest.mock('@managers/session_attributes_manager');
jest.mock('@managers/websocket_manager');
jest.mock('@queries/app/global', () => ({
    queryGlobalValue: jest.fn(),
    storeGlobal: jest.fn(),
}));
jest.mock('@queries/app/servers');
jest.mock('@queries/servers/user');
jest.mock('@screens/navigation');
jest.mock('@store/ephemeral_store');
jest.mock('@utils/file');
jest.mock('@utils/helpers');

describe('SessionManager', () => {
    const mockServerUrl = 'https://example.com';
    const mockServerDisplayName = 'Example Server';
    let appStateCallback: ((state: string) => void) | undefined;
    let SessionManager: SessionManagerClass;

    jest.mocked(isMainActivity).mockReturnValue(true);

    jest.mocked(DatabaseManager.getActiveServerUrl).mockResolvedValue(mockServerUrl);
    jest.mocked(DatabaseManager.getActiveServerDisplayName).mockResolvedValue(mockServerDisplayName);

    (CookieManager.get as jest.Mock).mockResolvedValue({
        cookie1: {name: 'cookie1'},
        cookie2: {name: 'cookie2'},
    });

    jest.mocked(getAllServerCredentials).mockResolvedValue([{serverUrl: mockServerUrl, userId: 'user_id', token: 'token'}]);
    jest.mocked(getAllServers).mockResolvedValue([]);
    jest.mocked(getServerDisplayName).mockResolvedValue(mockServerDisplayName);

    // Mock queryGlobalValue to return a resolved promise for cache migration check
    jest.mocked(queryGlobalValue).mockReturnValue({
        fetch: jest.fn().mockResolvedValue([{value: true}]),
    } as unknown as Query<GlobalModel>);

    beforeEach(() => {
        jest.clearAllMocks();

        AppState.currentState = 'active';
        Platform.OS = 'ios';

        jest.mocked(determineRouteFromLaunchProps).mockResolvedValue({route: '/', params: {}});

        // Reset queryGlobalValue mock to return cache migration as done
        jest.mocked(queryGlobalValue).mockReturnValue({
            fetch: jest.fn().mockResolvedValue([{value: true}]),
        } as unknown as Query<GlobalModel>);

        (AppState.addEventListener as jest.Mock).mockImplementation((event, callback) => {
            if (event === 'change' || event === 'focus' || event === 'blur') {
                appStateCallback = callback;
            }
            return {remove: jest.fn()};
        });

        SessionManager = new SessionManagerClass();
    });

    afterEach(() => {
        // Clear all timers to prevent Jest from hanging
        jest.clearAllTimers();

        // Remove all event listeners
        DeviceEventEmitter.removeAllListeners(Events.SERVER_LOGOUT);
        DeviceEventEmitter.removeAllListeners(Events.SESSION_EXPIRED);
    });

    describe('constructor', () => {
        it('should construct with Android correctly', async () => {
            Platform.OS = 'android';
            const manager = new SessionManagerClass();
            expect(manager).toBeDefined();
            expect(AppState.addEventListener).toHaveBeenCalledWith('blur', expect.any(Function));
            expect(AppState.addEventListener).toHaveBeenCalledWith('focus', expect.any(Function));
        });
    });

    it.each(['database', 'push key'])('recovers A after credential removal and %s failure while protecting a replacement login', async (failure) => {
        const original = {serverUrl: mockServerUrl, userId: 'a', requestedAt: 1, receipt: 'A'.repeat(43), tokenHash: 'binding-a', attempts: 1};
        let payload = JSON.stringify([original]);
        let credential: string | undefined = 'a';
        const read = jest.spyOn(Keychain, 'getGenericPassword').mockImplementation(async () => ({password: payload} as Keychain.UserCredentials));
        const write = jest.spyOn(Keychain, 'setGenericPassword').mockImplementation(async (_name, value) => {
            payload = value;
            return {service: 'unit-test'} as Keychain.Result;
        });
        const hash = jest.spyOn(receiptStore, 'deletionTokenHash').mockImplementation(async (t) => 'binding-' + t);
        jest.mocked(getStoredServerToken).mockImplementation(async () => credential);
        jest.mocked(removeServerCredentials).mockImplementation(async () => {
            credential = undefined;
        });
        const destroy = jest.mocked(DatabaseManager.destroyServerDatabase);
        destroy.mockResolvedValue(undefined);
        if (failure === 'database') {
            destroy.mockRejectedValueOnce(new Error('SQLite I/O failure'));
        } else {
            jest.mocked(removePushSigningKey).mockRejectedValueOnce(new Error('push key I/O failure'));
        }
        try {
            await expect(finishRecoveredDeletion(original)).rejects.toThrow('Local session cleanup incomplete');
            const [pending] = await receiptStore.getActiveDeletionReceipts();
            expect(pending.cleanup).toBe('pending');
            expect(credential).toBeUndefined();
            credential = 'b';
            expect(await finishRecoveredDeletion(pending)).toBe(false);
            expect(credential).toBe('b');
            expect(destroy).toHaveBeenCalledTimes(1);
            credential = undefined;
            expect(await finishRecoveredDeletion(pending)).toBe(true);
            expect((await receiptStore.getActiveDeletionReceipts())[0].cleanup).toBe('done');
            expect(destroy).toHaveBeenCalledTimes(2);
            expect(removePushSigningKey).toHaveBeenCalledWith(mockServerUrl, true);
        } finally {
            read.mockRestore();
            write.mockRestore();
            hash.mockRestore();
            jest.mocked(removeServerCredentials).mockReset();
            jest.mocked(getStoredServerToken).mockReset();
        }
    });

    describe('initialization', () => {
        it('should initialize correctly', async () => {
            SessionManager.init();
            expect(cancelAllSessionNotifications).toHaveBeenCalled();
        });

        it('should delete legacy cache on first init', async () => {
            // Mock cache migration as not done
            jest.mocked(queryGlobalValue).mockReturnValueOnce({
                fetch: jest.fn().mockResolvedValue([]),
            } as unknown as Query<GlobalModel>);

            SessionManager.init();

            // Wait for the async promise chain to complete
            await new Promise((resolve) => setImmediate(resolve));

            expect(deleteFileCacheByDir).toHaveBeenCalledWith('com.hackemist.SDImageCache');
        });

        it('should not delete legacy cache if migration already done', async () => {
            // Mock cache migration as already done
            jest.mocked(queryGlobalValue).mockReturnValueOnce({
                fetch: jest.fn().mockResolvedValue([{value: true}]),
            } as unknown as Query<GlobalModel>);

            SessionManager.init();

            // Wait for the async promise chain to complete
            await new Promise((resolve) => setImmediate(resolve));
            await new Promise((resolve) => setImmediate(resolve));

            expect(deleteFileCacheByDir).not.toHaveBeenCalledWith('com.hackemist.SDImageCache');
        });
    });

    describe('session termination', () => {
        it('should handle logout correctly', async () => {
            const event = {serverUrl: mockServerUrl, removeServer: true};
            DeviceEventEmitter.emit(Events.SERVER_LOGOUT, event);

            await TestHelper.wait(50);

            expect(removeServerCredentials).toHaveBeenCalledWith(mockServerUrl);
            expect(PushNotifications.removeServerNotifications).toHaveBeenCalledWith(mockServerUrl);
            expect(NetworkManager.invalidateClient).toHaveBeenCalledWith(mockServerUrl);
            expect(WebsocketManager.invalidateClient).toHaveBeenCalledWith(mockServerUrl);
            expect(SecurityManager.removeServer).toHaveBeenCalledWith(mockServerUrl);
            expect(EphemeralModeManager.removeServer).toHaveBeenCalledWith(mockServerUrl);
            expect(SessionAttributesManager.removeServer).toHaveBeenCalledWith(mockServerUrl);

            // No auditEventId on this event (a non-push-triggered logout) — still
            // flushes opportunistically, but has nothing to attach a reason to.
            expect(flushAuditQueue).toHaveBeenCalledWith(mockServerUrl);
            expect(attachAuditEventErrorReason).not.toHaveBeenCalled();
        });

        it('should handle session expiration', async () => {
            DeviceEventEmitter.emit(Events.SESSION_EXPIRED, mockServerUrl);

            await TestHelper.wait(50);

            expect(logout).toHaveBeenCalledWith(mockServerUrl, undefined, {skipEvents: true, skipServerLogout: true});
            expect(SecurityManager.removeServer).toHaveBeenCalledWith(mockServerUrl);
            expect(EphemeralModeManager.removeServer).toHaveBeenCalledWith(mockServerUrl);
            expect(SessionAttributesManager.removeServer).toHaveBeenCalledWith(mockServerUrl);
            expect(determineRouteFromLaunchProps).toHaveBeenCalled();
        });

        it('should flush the audit queue without attaching a reason when a push-triggered logout succeeds', async () => {
            const event = {serverUrl: mockServerUrl, auditEventId: 'audit-evt-1'};
            DeviceEventEmitter.emit(Events.SERVER_LOGOUT, event);

            await TestHelper.wait(50);

            expect(flushAuditQueue).toHaveBeenCalledWith(mockServerUrl);
            expect(attachAuditEventErrorReason).not.toHaveBeenCalled();
        });

        it('should attach a reason naming the failed operation before flushing when a push-triggered logout fails', async () => {
            jest.mocked(DatabaseManager.deleteServerDatabase).mockRejectedValueOnce(new Error('database is locked'));

            const event = {serverUrl: mockServerUrl, auditEventId: 'audit-evt-1'};
            DeviceEventEmitter.emit(Events.SERVER_LOGOUT, event);

            await TestHelper.wait(50);

            expect(attachAuditEventErrorReason).toHaveBeenCalledWith(mockServerUrl, 'audit-evt-1', 'terminateSession failed: databaseOperation');
            expect(flushAuditQueue).toHaveBeenCalledWith(mockServerUrl);
        });
    });

    describe('app state changes', () => {
        beforeEach(() => {
            SessionManager.init();
        });

        it('should handle active state', async () => {
            expect(appStateCallback).toBeDefined();
            if (appStateCallback) {
                jest.useFakeTimers();
                appStateCallback('active');
                expect(cancelAllSessionNotifications).toHaveBeenCalled();
                jest.useRealTimers();
            }
        });

        it('should handle inactive state', async () => {
            expect(appStateCallback).toBeDefined();
            if (appStateCallback) {
                appStateCallback('inactive');
                await TestHelper.wait(50);
                expect(scheduleSessionNotification).toHaveBeenCalled();
            }
        });
    });

    describe('cleanup operations', () => {
        beforeEach(() => {
            const mockCookies = {
                cookie1: {name: 'cookie1'},
                cookie2: {name: 'cookie2'},
            };
            (CookieManager.get as jest.Mock).mockResolvedValue(mockCookies);
            SessionManager.init();
        });

        it('should clear cookies correctly - iOS', async () => {
            Platform.OS = 'ios';
            DeviceEventEmitter.emit(Events.SERVER_LOGOUT, {
                serverUrl: mockServerUrl,
                removeServer: true,
            });

            await TestHelper.wait(450);

            expect(CookieManager.clearByName).toHaveBeenCalledWith(mockServerUrl, 'cookie1', false);
            expect(CookieManager.clearByName).toHaveBeenCalledWith(mockServerUrl, 'cookie2', false);
        });

        it('should clear cookies correctly - Android', async () => {
            Platform.OS = 'android';
            DeviceEventEmitter.emit(Events.SERVER_LOGOUT, {
                serverUrl: mockServerUrl,
                removeServer: true,
            });

            await TestHelper.wait(50);

            expect(CookieManager.flush).toHaveBeenCalled();
        });

        it('should clear file caches', async () => {
            DeviceEventEmitter.emit(Events.SERVER_LOGOUT, {
                serverUrl: mockServerUrl,
                removeServer: true,
            });

            await TestHelper.wait(50);

            expect(deleteFileCache).toHaveBeenCalledWith(mockServerUrl);
            expect(deleteFileCacheByDir).toHaveBeenCalledWith('mmPasteInput');
            expect(deleteFileCacheByDir).toHaveBeenCalledWith('thumbnails');
        });
    });
});
