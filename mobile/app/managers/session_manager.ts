// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {router} from 'expo-router';
import {AppState, type AppStateStatus, DeviceEventEmitter, type EventSubscription, type NativeEventSubscription, Platform} from 'react-native';

import {storeGlobal, storeOnboardingViewedValue} from '@actions/app/global';
import {attachAuditEventErrorReason} from '@actions/local/ephemeral_mode/audit_queue';
import {cancelAllSessionNotifications, terminateSession} from '@actions/local/session';
import {withSessionTransition} from '@actions/local/session/transition';
import {flushAuditQueue} from '@actions/remote/ephemeral_mode';
import {logout, scheduleSessionNotification} from '@actions/remote/session';
import {Events, Launch} from '@constants';
import {GLOBAL_IDENTIFIERS} from '@constants/database';
import {getDefaultThemeByAppearance} from '@context/theme';
import DatabaseManager from '@database/manager';
import {getAllServerCredentials} from '@init/credentials';
import {determineRouteFromLaunchProps} from '@init/launch';
import EphemeralModeManager from '@managers/ephemeral_mode_manager';
import SecurityManager from '@managers/security_manager';
import SessionAttributesManager from '@managers/session_attributes_manager';
import {queryGlobalValue} from '@queries/app/global';
import {getAllServers, getServerDisplayName} from '@queries/app/servers';
import {propsToParams} from '@screens/navigation';
import EphemeralStore from '@store/ephemeral_store';
import {getFullErrorMessage} from '@utils/errors';
import {deleteFileCacheByDir} from '@utils/file';
import {isMainActivity} from '@utils/helpers';
import {logDebug, logError} from '@utils/log';
import {addNewServer} from '@utils/server';

import type {LaunchType} from '@typings/launch';

type LogoutCallbackArg = {
    serverUrl: string;
    removeServer: boolean;
    auditEventId?: string;
    deletionAccepted?: boolean;
    stillOwner?: () => boolean;
}

export class SessionManagerSingleton {
    private previousAppState: AppStateStatus;
    private scheduling = false;
    private terminatingSessionUrl = new Set<string>();
    private appStateChangeListener: NativeEventSubscription | undefined;
    private appStateBlurListener: NativeEventSubscription | undefined;
    private appStateFocusListener: NativeEventSubscription | undefined;
    private serverLogoutListener: EventSubscription | undefined;
    private sessionExpiredListener: EventSubscription | undefined;

    constructor() {
        if (Platform.OS === 'android') {
            this.appStateBlurListener = AppState.addEventListener('blur', () => {
                this.onAppStateChange('inactive');
            });
            this.appStateFocusListener = AppState.addEventListener('focus', () => {
                this.onAppStateChange('active');
            });
        } else {
            this.appStateChangeListener = AppState.addEventListener('change', this.onAppStateChange);
        }

        this.serverLogoutListener = DeviceEventEmitter.addListener(Events.SERVER_LOGOUT, this.onLogout);
        this.sessionExpiredListener = DeviceEventEmitter.addListener(Events.SESSION_EXPIRED, this.onSessionExpired);

        this.previousAppState = AppState.currentState;
    }

    init() {
        logDebug('SessionManager: Initializing');
        cancelAllSessionNotifications();

        let updateToMigrationDone = false;
        queryGlobalValue(GLOBAL_IDENTIFIERS.CACHE_MIGRATION)?.fetch().then((records) => {
            const cacheMigrationDone = Boolean(records?.[0]?.value);
            if (!cacheMigrationDone) {
                if (Platform.OS === 'ios') {
                    deleteFileCacheByDir('com.hackemist.SDImageCache');
                } else if (Platform.OS === 'android') {
                    deleteFileCacheByDir('image_cache');
                    deleteFileCacheByDir('image_manager_disk_cache');
                }
                updateToMigrationDone = true;
            }
        }).finally(() => {
            if (updateToMigrationDone) {
                storeGlobal(GLOBAL_IDENTIFIERS.CACHE_MIGRATION, true);
            }
        });
    }

    cleanup() {
        this.appStateChangeListener?.remove();
        this.appStateBlurListener?.remove();
        this.appStateFocusListener?.remove();
        this.serverLogoutListener?.remove();
        this.sessionExpiredListener?.remove();
    }

    private scheduleAllSessionNotifications = async () => {
        if (!this.scheduling) {
            this.scheduling = true;
            const serverCredentials = await getAllServerCredentials();
            const promises: Array<Promise<{error: unknown} | {error?: undefined}>> = [];
            for (const {serverUrl} of serverCredentials) {
                promises.push(scheduleSessionNotification(serverUrl));
            }

            await Promise.all(promises);
            this.scheduling = false;
        }
    };

    private onAppStateChange = async (appState: AppStateStatus) => {
        if (appState === this.previousAppState || !isMainActivity()) {
            return;
        }

        this.previousAppState = appState;
        switch (appState) {
            case 'active':
                setTimeout(cancelAllSessionNotifications, 750);
                break;
            case 'inactive':
                this.scheduleAllSessionNotifications();
                break;
        }
    };

    logoutDeletedAccount = (serverUrl: string, stillOwner: () => Promise<boolean>, finishCleanup: () => Promise<unknown>, showRecoveryOnFailure = false) => withSessionTransition(serverUrl, async () => {
        if (!await stillOwner()) {
            return false;
        }
        try {
            await this.finishLogout({serverUrl, removeServer: true, deletionAccepted: true}, finishCleanup);
        } catch (error) {
            // The durable receipt keeps device cleanup retryable even after credentials or the DB are gone.
            if (showRecoveryOnFailure) {
                router.replace('/(unauthenticated)/deletion_status');
            }
            throw error;
        }
        return true;
    });

    private onLogout = async (event: LogoutCallbackArg) => {
        if (this.terminatingSessionUrl.has(event.serverUrl)) {
            return;
        }
        this.terminatingSessionUrl.add(event.serverUrl);
        try {
            await withSessionTransition(event.serverUrl, async () => {
                if (!event.stillOwner || event.stillOwner()) {
                    await this.finishLogout(event);
                }
            });
        } finally {
            this.terminatingSessionUrl.delete(event.serverUrl);
        }
    };

    private finishLogout = async ({serverUrl, removeServer, auditEventId, deletionAccepted}: LogoutCallbackArg, finishCleanup?: () => Promise<unknown>) => {
        const activeServerUrl = await DatabaseManager.getActiveServerUrl();
        const activeServerDisplayName = await DatabaseManager.getActiveServerDisplayName();

        const result = deletionAccepted ? await terminateSession(serverUrl, removeServer, true) : await terminateSession(serverUrl, removeServer);
        if (deletionAccepted && result.error) {
            throw new Error('Local session cleanup incomplete');
        }
        await finishCleanup?.();
        await this.recordSessionWipeOutcome(serverUrl, auditEventId, result);
        SecurityManager.removeServer(serverUrl);
        EphemeralModeManager.removeServer(serverUrl);
        SessionAttributesManager.removeServer(serverUrl);

        if (activeServerUrl === serverUrl) {
            let displayName = '';
            let launchType: LaunchType = Launch.AddServer;
            if (!Object.keys(DatabaseManager.serverDatabases).length) {
                EphemeralStore.setTheme(getDefaultThemeByAppearance());
                launchType = Launch.Normal;

                if (activeServerDisplayName) {
                    displayName = activeServerDisplayName;
                }
            }

            // set the onboardingViewed value to false so the launch will show the onboarding screen after all servers were removed
            const servers = await getAllServers();
            if (!servers.length) {
                await storeOnboardingViewedValue(false);
            }
            const launchRoute = deletionAccepted ? {route: '/(unauthenticated)/deletion_status', params: {}} :await determineRouteFromLaunchProps({launchType, serverUrl, displayName});

            requestAnimationFrame(() => {
                router.replace({pathname: launchRoute.route, params: propsToParams(launchRoute.params)});
            });
        }
        return result;
    };

    // Runs for every logout; without an auditEventId (non-push triggers) only the opportunistic flush runs.
    private recordSessionWipeOutcome = async (
        serverUrl: string,
        auditEventId: string | undefined,
        result: Awaited<ReturnType<typeof terminateSession>>,
    ) => {
        try {
            if (auditEventId && result.error) {
                const reason = result.error.map(({operation}) => operation).join(', ');
                await attachAuditEventErrorReason(serverUrl, auditEventId, `terminateSession failed: ${reason}`);
            }
        } catch (error) {
            logError('SessionManager.recordSessionWipeOutcome', getFullErrorMessage(error));
        } finally {
            flushAuditQueue(serverUrl);
        }
    };

    private onSessionExpired = async (serverUrl: string) => {
        this.terminatingSessionUrl.add(serverUrl);

        try {
        // logout is not doing anything in this scenario, but we keep it
        // to keep the same flow as other logout scenarios.
            await logout(serverUrl, undefined, {skipServerLogout: true, skipEvents: true});

            await terminateSession(serverUrl, false);
            SecurityManager.removeServer(serverUrl);
            EphemeralModeManager.removeServer(serverUrl);
            SessionAttributesManager.removeServer(serverUrl);

            const activeServerUrl = await DatabaseManager.getActiveServerUrl();
            const serverDisplayName = await getServerDisplayName(serverUrl);

            const launchRoute = await determineRouteFromLaunchProps({launchType: Launch.Normal, serverUrl, displayName: serverDisplayName});
            router.replace({pathname: launchRoute.route, params: propsToParams(launchRoute.params)});
            if (activeServerUrl) {
                addNewServer(EphemeralStore.getTheme(), serverUrl, serverDisplayName);
            } else {
                EphemeralStore.setTheme(getDefaultThemeByAppearance());
            }
        } finally {
            this.terminatingSessionUrl.delete(serverUrl);
        }
    };
}

const SessionManager = new SessionManagerSingleton();
export default SessionManager;
