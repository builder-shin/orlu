// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {createIntl} from 'react-intl';
import {Alert, DeviceEventEmitter, Platform} from 'react-native';

import {cancelSessionNotification, findSession} from '@actions/local/session';
import * as deletionApi from '@client/rest/account_deletion';
import {Events} from '@constants';
import {GLOBAL_IDENTIFIERS, SYSTEM_IDENTIFIERS} from '@constants/database';
import DatabaseManager from '@database/manager';
import * as credentialStore from '@init/credentials';
import * as receiptStore from '@init/deletion_receipts';
import NetworkManager from '@managers/network_manager';
import SessionManager from '@managers/session_manager';
import WebsocketManager from '@managers/websocket_manager';
import {getCurrentUserId} from '@queries/servers/system';
import TestHelper from '@test/test_helper';
import {logWarning} from '@utils/log';

import {submitAccountDeletion} from './account_deletion';
import {
    addPushProxyVerificationStateFromLogin,
    forceLogoutIfNecessary,
    fetchSessions,
    login,
    logout,
    scheduleSessionNotification,
    sendPasswordResetEmail,
    ssoLogin,
} from './session';

import type ServerDataOperator from '@database/operator/server_data_operator';
import type {LoginArgs} from '@typings/database/database';

const intl = createIntl({
    locale: 'en',
    messages: {},
});

const serverUrl = 'baseHandler.test.com';
let operator: ServerDataOperator;

const user1 = TestHelper.fakeUser({id: 'userid1', username: 'user1', email: 'user1@example.com', roles: ''});

const session1 = {id: 'sessionid1', user_id: user1.id, device_id: 'deviceid', props: {csrf: 'csrfid'}} as Session;

const throwFunc = () => {
    throw Error('error');
};

const mockClient = {
    getBaseRoute: () => serverUrl,
    requestHeaders: {Authorization: ''},
    requestAccountDeletion: jest.fn(),
    login: jest.fn(() => user1),
    setCSRFToken: jest.fn(),
    setClientCredentials: jest.fn(),
    getClientConfigOld: jest.fn(() => ({})),
    getClientLicenseOld: jest.fn(() => ({})),
    getSessions: jest.fn(() => [session1]),
    sendPasswordResetEmail: jest.fn(() => ({status: 200})),
    getMe: jest.fn(() => user1),
    logout: jest.fn(),
};

const mockWebsocketClient = {
    close: jest.fn(),
};

let mockGetPushProxyVerificationState: jest.Mock;
jest.mock('@store/ephemeral_store', () => {
    const original = jest.requireActual('@store/ephemeral_store');
    mockGetPushProxyVerificationState = jest.fn(() => 'verified');
    return {
        ...original,
        getPushProxyVerificationState: mockGetPushProxyVerificationState,
        clearPendingPreauthSecret: jest.fn(),
    };
});

jest.mock('@queries/app/global', () => {
    const original = jest.requireActual('@queries/app/global');
    return {
        ...original,
        getDeviceToken: jest.fn().mockResolvedValue('apple_rn-v2:standard-token'),
        getVoIPDeviceToken: jest.fn().mockResolvedValue('apple_rn-v2:voip-token'),
    };
});

let mockFetch: jest.Mock;
jest.mock('@react-native-community/netinfo', () => {
    const original = jest.requireActual('@react-native-community/netinfo');
    mockFetch = jest.fn(() => ({isInternetReachable: true}));
    return {
        ...original,
        fetch: mockFetch,
    };
});

let mockCancelLocalNotification: jest.Mock;
jest.mock('react-native-notifications', () => {
    const original = jest.requireActual('react-native-notifications');
    mockCancelLocalNotification = jest.fn();
    return {
        ...original,
        Notifications: {
            ...original.Notifications,
            cancelLocalNotification: mockCancelLocalNotification,
        },
    };
});

let mockGetCSRFFromCookie: jest.Mock;
jest.mock('@utils/security', () => {
    const original = jest.requireActual('@utils/security');
    mockGetCSRFFromCookie = jest.fn(() => 'csrfid');
    return {
        ...original,
        getCSRFFromCookie: mockGetCSRFFromCookie,
    };
});

jest.mock('@utils/log', () => {
    const original = jest.requireActual('@utils/log');
    return {
        ...original,
        logWarning: jest.fn(),
    };
});

describe('Session Actions', () => {
    beforeAll(() => {
    // @ts-ignore
        NetworkManager.getClient = () => mockClient;
        NetworkManager.getExistingClient = NetworkManager.getClient;

        // @ts-ignore
        WebsocketManager.getClient = () => mockWebsocketClient;
    });

    beforeEach(async () => {
        await DatabaseManager.init([serverUrl]);
        operator = DatabaseManager.serverDatabases[serverUrl]!.operator;
    });

    afterEach(async () => {
        await DatabaseManager.destroyServerDatabase(serverUrl);
    });

    describe('sessions', () => {
        it('addPushProxyVerificationStateFromLogin - handle not found database', async () => {
            const result = await addPushProxyVerificationStateFromLogin('foo');
            expect(result).toBeDefined();
            expect(result.error).toBeDefined();
        });

        it('addPushProxyVerificationStateFromLogin - no verification', async () => {
            mockGetPushProxyVerificationState.mockImplementationOnce(() => '');
            const result = await addPushProxyVerificationStateFromLogin(serverUrl);
            expect(result).toBeDefined();
            expect(result.error).toBeUndefined();
        });

        it('addPushProxyVerificationStateFromLogin - base case', async () => {
            const result = await addPushProxyVerificationStateFromLogin(serverUrl);
            expect(result).toBeDefined();
            expect(result.error).toBeUndefined();
        });

        it('forceLogoutIfNecessary - handle not found database', async () => {
            const result = await forceLogoutIfNecessary('foo', {});
            expect(result).toBeDefined();
            expect(result.error).toBeTruthy();
            expect(result.logout).toBe(false);
        });

        it('forceLogoutIfNecessary - logout expected from 401', async () => {
            await operator.handleSystem({systems: [{id: SYSTEM_IDENTIFIERS.CURRENT_USER_ID, value: user1.id}], prepareRecordsOnly: false});

            const result = await forceLogoutIfNecessary(serverUrl, {status_code: 401, url: '/api/v4/users/me'});
            expect(result).toBeDefined();
            expect(result.error).toBeNull();
            expect(result.logout).toBe(true);
        });

        it('forceLogoutIfNecessary - logout not expected', async () => {
            await operator.handleSystem({systems: [{id: SYSTEM_IDENTIFIERS.CURRENT_USER_ID, value: user1.id}], prepareRecordsOnly: false});

            const result = await forceLogoutIfNecessary(serverUrl, {status_code: 500, url: '/api/v4/users/me'});
            expect(result).toBeDefined();
            expect(result.error).toBeNull();
            expect(result.logout).toBe(false);
        });

        it('fetchSessions - handle error', async () => {
            mockClient.getSessions.mockImplementationOnce(jest.fn(throwFunc));
            const result = await fetchSessions('foo', '');
            expect(result).toBeUndefined();
        });

        it('fetchSessions - handle client error', async () => {
            jest.spyOn(NetworkManager, 'getClient').mockImplementationOnce(throwFunc);

            const result = await fetchSessions(serverUrl, user1.id);
            expect(result).toBeUndefined();
        });

        it('fetchSessions - base case', async () => {
            const result = await fetchSessions(serverUrl, user1.id);
            expect(result).toBeDefined();
            expect(result?.length).toBe(1);
        });

        it('login - base case', async () => {
            const result = await login(serverUrl, {config: {DiagnosticId: 'diagnosticid'}} as LoginArgs);
            expect(result).toBeDefined();
            expect(result.error).toBeUndefined();
            expect(result.failed).toBe(false);
        });

        it.each([202, 401])('keeps B after B logs in and A receives a delayed %s', async (code) => {
            await operator.handleSystem({systems: [{id: SYSTEM_IDENTIFIERS.CURRENT_USER_ID, value: 'account-a'}], prepareRecordsOnly: false});
            mockClient.requestHeaders.Authorization = 'BEARER first';
            const selected = jest.spyOn(DatabaseManager, 'getActiveServerUrl').mockResolvedValue(serverUrl);
            const stored = jest.spyOn(credentialStore, 'getStoredServerToken').mockResolvedValue('first');
            const credentials = jest.spyOn(credentialStore, 'getServerCredentials').mockResolvedValue({serverUrl, token: 'first', userId: 'first'});
            const hash = jest.spyOn(receiptStore, 'deletionTokenHash').mockResolvedValue('binding');
            const receipt = jest.spyOn(receiptStore, 'prepareDeletionReceipt').mockResolvedValue({serverUrl, userId: 'account-a', receipt: 'local-only', requestedAt: 1});
            const status = {status: 'processing', requested_at: 1} as const;
            const lookup = jest.spyOn(deletionApi, 'getAnonymousDeletionStatus').mockResolvedValue(status);
            const logoutAccount = jest.spyOn(SessionManager, 'logoutDeletedAccount');
            let finish!: () => void;
            let started!: () => void;
            const sent = new Promise<void>((resolve) => {
                started = resolve;
            });
            mockClient.requestAccountDeletion.mockImplementationOnce(() => new Promise((resolve, reject) => {
                finish = () => (code === 202 ? resolve(status) : reject(Object.assign(new Error('expired'), {status_code: 401})));
                started();
            }));
            try {
                const firstRequest = submitAccountDeletion(serverUrl, 'account-a', 'sample', '');
                await sent;
                mockClient.login.mockImplementationOnce(() => {
                    mockClient.requestHeaders.Authorization = 'BEARER second';
                    stored.mockResolvedValue('second');
                    credentials.mockResolvedValue({serverUrl, token: 'second', userId: 'second'});
                    return user1;
                });
                const signedIn = await login(serverUrl, {config: {DiagnosticId: 'diagnosticid'}} as LoginArgs);
                expect(signedIn.failed).toBe(false);
                const currentDatabase = DatabaseManager.serverDatabases[serverUrl]!.database;
                expect(await getCurrentUserId(currentDatabase)).toBe(user1.id);
                finish();
                expect(await firstRequest).toBe('previousAccount');
                expect(DatabaseManager.serverDatabases[serverUrl]?.database).toBe(currentDatabase);
                expect(await getCurrentUserId(currentDatabase)).toBe(user1.id);
                expect((await credentialStore.getServerCredentials(serverUrl))?.token).toBe('second');
                expect(logoutAccount).not.toHaveBeenCalled();
            } finally {
                mockClient.requestHeaders.Authorization = '';
                selected.mockRestore();
                stored.mockRestore();
                credentials.mockRestore();
                hash.mockRestore();
                receipt.mockRestore();
                lookup.mockRestore();
                logoutAccount.mockRestore();
            }
        });

        it('login - handle throw on login request', async () => {
            mockClient.login.mockImplementationOnce(jest.fn(throwFunc));

            const result = await login(serverUrl, {config: {DiagnosticId: 'diagnosticid'}} as LoginArgs);
            expect(result).toBeDefined();
            expect(result.error).toBeDefined();
            expect(result.failed).toBe(true);
        });

        it('login - handle throw after login request', async () => {
            jest.spyOn(DatabaseManager, 'setActiveServerDatabase').mockImplementationOnce(throwFunc);

            const result = await login(serverUrl, {config: {DiagnosticId: 'diagnosticid'}} as LoginArgs);
            expect(result).toBeDefined();
            expect(result.error).toBeDefined();
            expect(result.failed).toBe(false);
        });

        it('cancelSessionNotification - handle not found database', async () => {
            const result = await cancelSessionNotification('foo');
            expect(result).toBeDefined();
            expect(result.error).toBeDefined();
        });

        it('cancelSessionNotification - base case', async () => {
            await operator.handleSystem({
                systems: [{
                    id: SYSTEM_IDENTIFIERS.SESSION_EXPIRATION,
                    value: {
                        id: 'sessionid1',
                        notificationId: 'notificationid',
                        expiresAt: 123,
                    },
                }],
                prepareRecordsOnly: false,
            });

            const result = await cancelSessionNotification(serverUrl);
            expect(result).toBeDefined();
            expect(result.error).toBeUndefined();
        });

        it('cancelSessionNotification - no expired session', async () => {
            const result = await cancelSessionNotification(serverUrl);
            expect(result).toBeDefined();
            expect(result.error).toBeUndefined();
        });

        it('scheduleSessionNotification - handle not found database', async () => {
            const result = await scheduleSessionNotification('foo');
            expect(result).toBeDefined();
            expect(result.error).toBeDefined();
        });

        it('scheduleSessionNotification - base case', async () => {
            await operator.handleSystem({
                systems: [{
                    id: SYSTEM_IDENTIFIERS.SESSION_EXPIRATION,
                    value: {
                        id: 'sessionid1',
                        notificationId: 'notificationid',
                        expiresAt: 123,
                    },
                }],
                prepareRecordsOnly: false,
            });

            const result = await scheduleSessionNotification(serverUrl);
            expect(result).toBeDefined();
            expect(result.error).toBeUndefined();
        });

        it('scheduleSessionNotification - no session', async () => {
            mockClient.getSessions.mockImplementationOnce(() => []);
            const result = await scheduleSessionNotification(serverUrl);
            expect(result).toBeDefined();
            expect(result.error).toBeUndefined();
        });

        it('scheduleSessionNotification - null sessions', async () => {
            mockClient.getSessions.mockImplementationOnce(() => null as any);
            const result = await scheduleSessionNotification(serverUrl);
            expect(result).toBeDefined();
            expect(result.error).toBeUndefined();
        });

        it('sendPasswordResetEmail - handle error', async () => {
            mockClient.sendPasswordResetEmail.mockImplementationOnce(jest.fn(throwFunc));
            const result = await sendPasswordResetEmail('foo', '');
            expect(result).toBeDefined();
            expect(result.error).toBeDefined();
        });

        it('sendPasswordResetEmail - base case', async () => {
            const result = await sendPasswordResetEmail(serverUrl, user1.email);
            expect(result).toBeDefined();
            expect(result.error).toBeUndefined();
            expect(result.status).toBe(200);
        });

        it('ssoLogin - handle error', async () => {
            mockClient.getMe.mockImplementationOnce(jest.fn(throwFunc));
            const result = await ssoLogin('foo', '', '', '', '');
            expect(result).toBeDefined();
            expect(result.error).toBeDefined();
            expect(result.failed).toBe(true);
        });

        it('ssoLogin - base case', async () => {
            const result = await ssoLogin(serverUrl, 'servername', 'diagnosticid', 'authtoken', 'csrftoken');
            expect(result).toBeDefined();
            expect(result.error).toBeUndefined();
            expect(result.failed).toBe(false);
        });

        it('ssoLogin - handle throw after login request', async () => {
            jest.spyOn(DatabaseManager, 'setActiveServerDatabase').mockImplementationOnce(throwFunc);

            const result = await ssoLogin(serverUrl, 'servername', 'diagnosticid', 'authtoken', 'csrftoken');
            expect(result).toBeDefined();
            expect(result.error).toBeDefined();
            expect(result.failed).toBe(false);
        });

        it('findSession - handle not found database', async () => {
            const result = await findSession('foo', []);
            expect(result).toBeUndefined();
        });

        it('findSession - by id', async () => {
            await operator.handleSystem({
                systems: [{
                    id: SYSTEM_IDENTIFIERS.SESSION_EXPIRATION,
                    value: {
                        id: 'sessionid1',
                        notificationId: 'notificationid',
                        expiresAt: 123,
                    },
                }],
                prepareRecordsOnly: false,
            });

            const session = await findSession(serverUrl, [session1]);
            expect(session).toBeDefined();
        });

        it('findSession - by device', async () => {
            await DatabaseManager.appDatabase?.operator.handleGlobal({
                globals: [{id: GLOBAL_IDENTIFIERS.DEVICE_TOKEN, value: 'deviceid'}],
                prepareRecordsOnly: false,
            });

            const session = await findSession(serverUrl, [session1]);
            expect(session).toBeDefined();
        });

        it('findSession - non-match device token', async () => {
            await DatabaseManager.appDatabase?.operator.handleGlobal({
                globals: [{id: GLOBAL_IDENTIFIERS.DEVICE_TOKEN, value: 'diffdeviceid'}],
                prepareRecordsOnly: false,
            });

            const session = await findSession(serverUrl, [session1]);
            expect(session).toBeDefined();
        });

        it('findSession - by csrf', async () => {
            const session = await findSession(serverUrl, [session1]);
            expect(session).toBeDefined();
        });

        it('findSession - no csrf token', async () => {
            mockGetCSRFFromCookie.mockResolvedValueOnce('');
            const session = await findSession(serverUrl, [session1]);
            expect(session).toBeUndefined();
        });

        it('findSession - by os', async () => {
            const session = await findSession(serverUrl, [{...session1, props: {os: Platform.OS, csrf: 'diffcsrfid'}}]);
            expect(session).toBeDefined();
        });

        it('findSession - handle error', async () => {
            jest.spyOn(DatabaseManager, 'getServerDatabaseAndOperator').mockImplementationOnce(throwFunc);
            const result = await findSession(serverUrl, []);
            expect(result).toBeUndefined();
        });
    });

    describe('logout', () => {
        const mockEmit = jest.spyOn(DeviceEventEmitter, 'emit').mockImplementation(() => true);
        const mockAlert = jest.spyOn(Alert, 'alert').mockImplementation(() => true);

    type TestCase = {
        options: {
            skipServerLogout: boolean;
            logoutOnAlert: boolean;
            removeServer: boolean;
            skipEvents: boolean;
        };
        withIntl: boolean;
        clientReturnError: boolean;
    }

    const testCases: TestCase[] = [];
    for (const skipServerLogout of [false, true]) {
        for (const logoutOnAlert of [false, true]) {
            for (const removeServer of [false, true]) {
                for (const skipEvents of [false, true]) {
                    for (const withIntl of [false, true]) {
                        for (const clientReturnError of [false, true]) {
                            testCases.push({options: {
                                skipServerLogout,
                                logoutOnAlert,
                                removeServer,
                                skipEvents},
                            withIntl,
                            clientReturnError});
                        }
                    }
                }
            }
        }
    }

    test.each(testCases)('%j', async ({clientReturnError, options, withIntl}) => {
        if (clientReturnError) {
            mockClient.logout.mockImplementationOnce(() => {
                throw new Error('logout error');
            });
        } else {
            mockClient.logout = jest.fn(() => ({status: 'OK'}));
        }

        const mockFormatMessage = jest.spyOn(intl, 'formatMessage');

        const shouldCallClient = !options.skipServerLogout;
        const shouldLogWarning = shouldCallClient && clientReturnError;
        const shouldShowAlert = shouldCallClient && clientReturnError;
        const shouldEmit = !options.skipEvents;
        const shouldEmitBeforeAlert = shouldEmit && (!shouldShowAlert || options.logoutOnAlert);
        const shouldEmitAfterAlert = shouldEmit && !shouldEmitBeforeAlert;
        const expectedResult = !(shouldShowAlert && !options.logoutOnAlert);
        const shouldCloseWebsocket = options.skipServerLogout || !clientReturnError || options.logoutOnAlert;

        const clientCalls = shouldCallClient ? 1 : 0;
        const alertButtons = options.logoutOnAlert ? 1 : 2;

        const result = await logout(serverUrl, withIntl ? intl : undefined, {...options});

        expect(result.data).toBe(expectedResult);
        expect(mockClient.logout).toHaveBeenCalledTimes(clientCalls);
        if (shouldLogWarning) {
            expect(logWarning).toHaveBeenCalled();
        }

        if (shouldEmitBeforeAlert) {
            expect(mockEmit).toHaveBeenCalledWith(Events.SERVER_LOGOUT, {serverUrl, removeServer: options.removeServer});
        } else {
            expect(mockEmit).not.toHaveBeenCalled();
        }

        if (shouldCloseWebsocket) {
            expect(mockWebsocketClient.close).toHaveBeenCalledWith(true);
        } else {
            expect(mockWebsocketClient.close).not.toHaveBeenCalled();
        }

        if (shouldShowAlert) {
            if (withIntl) {
                expect(mockFormatMessage).toHaveBeenCalled();
            }
            expect(mockAlert).toHaveBeenCalled();
            expect(mockAlert.mock.calls[0][2]).toHaveLength(alertButtons);
            if (alertButtons === 2) {
                mockAlert.mock.calls[0][2]?.[0].onPress?.();
                expect(mockClient.logout).toHaveBeenCalledTimes(clientCalls);
                expect(mockEmit).toHaveBeenCalledTimes(0);
            }

            mockAlert.mock.calls[0][2]?.[alertButtons - 1].onPress?.(); // Last button should be confirm
            expect(mockClient.logout).toHaveBeenCalledTimes(clientCalls);
            if (shouldEmitAfterAlert) {
                expect(mockEmit).toHaveBeenCalledWith(Events.SERVER_LOGOUT, {serverUrl, removeServer: options.removeServer});
            } else {
                expect(mockEmit).toHaveBeenCalledTimes(shouldEmitBeforeAlert ? 1 : 0);
            }
        } else {
            expect(mockFormatMessage).not.toHaveBeenCalled();
            expect(mockAlert).not.toHaveBeenCalled();
        }
    });
    });
});
