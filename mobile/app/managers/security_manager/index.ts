// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

/* eslint-disable max-lines */

import Emm, {AuthenticationOutcome} from '@orlu/react-native-emm';
import {isRootedExperimentalAsync} from 'expo-device';
import {AppState, DeviceEventEmitter, type AppStateStatus} from 'react-native';

import {Events} from '@constants';
import DatabaseManager from '@database/manager';
import {DEFAULT_LOCALE, getTranslations} from '@i18n';
import ManagedApp from '@init/managed_app';
import {queryAllActiveServers} from '@queries/app/servers';
import {getSecurityConfig} from '@queries/servers/system';
import {
    messages,
    showAuthenticationInterruptedAlert,
    showBiometricFailureAlert,
    showDeviceNotTrustedAlert,
    showNotSecuredAlert,
} from '@utils/alerts';
import {getFullErrorMessage} from '@utils/errors';
import {isMainActivity} from '@utils/helpers';
import {logDebug, logError} from '@utils/log';
import {handleAppStateResume} from '@utils/security/app_state';
import {getAuthenticationOutcome, probeDeviceSecured} from '@utils/security/authentication';
import {AuthenticationSource, PROMPT_AUTH_AFTER} from '@utils/security/constants';

type SecurityManagerServerConfig = {
    Biometrics?: boolean;
    JailbreakProtection?: boolean;
    PreventScreenCapture?: boolean;
    authenticated?: boolean;
    lastAccessed?: number;
    siteName?: string;
};

type SecurityManagerServersCollection = Record<string, SecurityManagerServerConfig>;

type AuthenticationAttemptOutcome = 'success' | 'notSecured' | 'failed' | 'interrupted';

class SecurityManagerSingleton {
    activeServer?: string;
    serverConfig: SecurityManagerServersCollection = {};
    backgroundSince = 0;
    previousAppState?: AppStateStatus;
    initialized = false;
    started = false;
    isCheckingBiometrics = false;

    constructor() {
        AppState.addEventListener('change', this.onAppStateChange);
        DeviceEventEmitter.addListener(Events.ACTIVE_SERVER_CHANGED, this.setActiveServer);
        DeviceEventEmitter.addListener(Events.CONFIG_CHANGED, this.onConfigChanged);
    }

    /**
     * Initializes SecurityManager by loading server configs
     * Should be called during app startup in app/init/app.ts
     */
    async init() {
        if (this.initialized) {
            return;
        }

        logDebug('SecurityManager: Initializing');

        const loadServerConfig = async (serverUrl: string) => {
            try {
                // Get security config from server database
                const {database} = DatabaseManager.getServerDatabaseAndOperator(serverUrl);
                const config = await getSecurityConfig(database);

                // Add server to config map
                this.addServer(serverUrl, config, false);
            } catch (error) {
                logError('SecurityManager: Failed to load config for server', {error});
            }
        };

        try {
            // Query all active servers from app database
            const servers = await queryAllActiveServers()?.fetch();
            if (!servers || servers.length === 0) {
                logDebug('SecurityManager: No active servers found');
                this.initialized = true;
                return;
            }

            // Fetch configs for all servers in parallel
            await Promise.all(servers.map((server) => loadServerConfig(server.url)));
        } catch (error) {
            logError('SecurityManager: Failed to initialize', error);
        }

        this.initialized = true;
    }

    /**
     * Start method applies security policies to the active server
     * Should be called from Home screen after rendering
     */
    async start() {
        if (this.started) {
            return;
        }

        this.started = true;
        const serverUrl = await DatabaseManager.getActiveServerUrl();
        if (!serverUrl) {
            logDebug('SecurityManager: No active server to start');
            return;
        }

        // Delegate all logic to setActiveServer
        this.setActiveServer({serverUrl});
    }

    /**
     * Cleanup event listeners (for testing or shutdown)
     */
    cleanup() {
        logDebug('SecurityManager: Cleaning up');

        this.initialized = false;
        this.serverConfig = {};
        this.activeServer = undefined;
        this.started = false;
    }

    /**
     * Handles app state changes to prompt authentication when resuming from background.
     */
    onAppStateChange = async (appState: AppStateStatus) => {
        const server = this.activeServer ?? '';
        const config = this.getServerConfig(server);

        await handleAppStateResume(appState, this, {
            isEnabled: () => {
                if (this.isAuthenticationHandledByEmm() || !config) {
                    return false;
                }

                return Boolean(config.Biometrics) && isMainActivity();
            },
            isGateOpen: () => this.isCheckingBiometrics,
            shouldBlock: () => this.isDeviceJailbroken(server),
            authenticate: () => this.authenticateWithBiometrics(server),
            promptWhenNotExpired: false,
            source: AuthenticationSource.SecurityManager,
        });
    };

    /**
     * Handles config changes from app
     */
    onConfigChanged = async (event: {serverUrl: string; config: SecurityClientConfig}) => {
        const {serverUrl, config} = event;
        logDebug('SecurityManager: Config changed');

        // Update server config
        const existingConfig = this.serverConfig[serverUrl] || {};

        this.serverConfig[serverUrl] = {
            ...existingConfig,
            siteName: config.SiteName,
            Biometrics: config.MobileEnableBiometrics === 'true',
            JailbreakProtection: config.MobileJailbreakProtection === 'true',
            PreventScreenCapture: config.MobilePreventScreenCapture === 'true',
        };

        if (serverUrl === this.activeServer) {
            this.setScreenCapturePolicy(serverUrl);
        }
    };

    /**
     * Checks if EMM is already enabled and setup
     * to handle biometric / passcode authentication.
     */
    isAuthenticationHandledByEmm = () => {
        return ManagedApp.enabled && ManagedApp.inAppPinCode;
    };

    /**
     * Checks if EMM is already enabled and setup
     * to handle jailbreak protection.
     */
    isJalbreakProtectionHandledByEmm = () => {
        return ManagedApp.enabled && ManagedApp.cacheConfig?.jailbreakProtection === 'true';
    };

    /**
     * Checks if EMM is already enabled and setup
     * to handle screenshot protection.
     */
    isScreenshotProtectionHandledByEmm = () => {
        return ManagedApp.enabled && ManagedApp.cacheConfig?.blurApplicationScreen === 'true';
    };

    /**
     * Get the configuration of a server to prevent screenshots.
     */
    isScreenCapturePrevented = (server: string) => {
        const config = this.getServerConfig(server);
        if (!config) {
            return false;
        }

        return config.PreventScreenCapture == null ? false : config.PreventScreenCapture;
    };

    /**
     * Checks if the device is Jailbroken or Rooted.
     */
    isDeviceJailbroken = async (server: string, siteName?: string) => {
        if (this.isJalbreakProtectionHandledByEmm()) {
            return false;
        }

        const config = this.getServerConfig(server);
        if (!config && !siteName) {
            return false;
        }

        if (config?.JailbreakProtection || siteName) {
            const isRooted = await isRootedExperimentalAsync();
            if (isRooted) {
                showDeviceNotTrustedAlert(server, siteName, DEFAULT_LOCALE);
                return true;
            }
        }

        return false;
    };

    /**
     * Add the config for a server.
     */
    addServer = async (server: string, config?: SecurityClientConfig, authenticated = false) => {
        const mobileConfig: SecurityManagerServerConfig = {
            siteName: config?.SiteName,
            Biometrics: config?.MobileEnableBiometrics === 'true',
            JailbreakProtection: config?.MobileJailbreakProtection === 'true',
            PreventScreenCapture: config?.MobilePreventScreenCapture === 'true',
            authenticated,
        };

        this.serverConfig[server] = mobileConfig;
    };

    /**
     * Removes a configured server, to be called on logout.
     */
    removeServer = async (server: string) => {
        delete this.serverConfig[server];
        if (server === this.activeServer) {
            this.initialized = false;
            this.activeServer = undefined;
            this.setScreenCapturePolicy('');
        }
    };

    /**
     * Get the configuration of a server.
     */
    getServerConfig = (server: string): SecurityManagerServerConfig| undefined => {
        return this.serverConfig[server];
    };

    /**
     * Switches the active server and applies security policies.
     * Called via ACTIVE_SERVER_CHANGED event or directly.
     *
     * @param serverUrl - Server URL to activate
     * @param options - Optional skip flags for certain checks
     */
    setActiveServer = async ({serverUrl, options}: {serverUrl: string; options?: ActiveServerOptions}) => {
        const opts = options || {};

        if (this.activeServer === serverUrl && !opts.forceSwitch) {
            // active server is not changing, so no need to do anything here
            return;
        }

        // Update active server tracking
        if (this.activeServer && this.serverConfig[this.activeServer]) {
            this.serverConfig[this.activeServer].lastAccessed = Date.now();
        }

        if (!this.serverConfig[serverUrl]) {
            return;
        }

        this.activeServer = serverUrl;
        this.serverConfig[serverUrl].lastAccessed = Date.now();
        this.setScreenCapturePolicy(serverUrl);

        // Security checks: jailbreak first, then biometrics

        // 1. Check jailbreak protection
        if (!opts.skipJailbreakCheck) {
            const isJailbroken = await this.isDeviceJailbroken(serverUrl);
            if (isJailbroken) {
                return;
            }
        }

        // 2. Check biometric authentication
        if (!opts.skipBiometricCheck) {
            await this.authenticateWithBiometricsIfNeeded(serverUrl);
        }
    };

    /**
     * Determines if biometric authentication should be prompted.
     */
    authenticateWithBiometricsIfNeeded = async (server: string) => {
        if (this.isAuthenticationHandledByEmm()) {
            return true;
        }

        const config = this.getServerConfig(server);
        if (!config) {
            return true;
        }

        if (config?.Biometrics) {
            const lastAccessed = config?.lastAccessed ?? 0;
            const timeSinceLastAccessed = Date.now() - lastAccessed;
            if (timeSinceLastAccessed >= PROMPT_AUTH_AFTER || config.authenticated === false) {
                return this.authenticateWithBiometrics(server);
            }
        }

        return true;
    };

    private shouldBlurOnAuthenticate = (server: string) => {
        return server === this.activeServer && this.isScreenCapturePrevented(server);
    };

    /**
     * Runs one attempt at both gates: is the device secured, then authenticate.
     */
    private runAuthenticationAttempt = async (
        server: string,
        config: SecurityManagerServerConfig | undefined,
        siteName: string | undefined,
        locale: string,
    ): Promise<AuthenticationAttemptOutcome> => {
        const secured = await probeDeviceSecured(AuthenticationSource.SecurityManager);
        if (secured === 'notSecured' && config) {
            config.authenticated = false;
        }
        if (secured !== 'secured') {
            return secured;
        }

        const translations = getTranslations(locale);

        try {
            await Emm.authenticate({
                reason: translations[messages.securedBy.id].replace('{vendor}', siteName || config?.siteName || 'orlu'),
                fallback: true,
                supressEnterPassword: false,
                blurOnAuthenticate: this.shouldBlurOnAuthenticate(server),
            });

            if (config) {
                config.authenticated = true;
            }

            return 'success';
        } catch (error) {
            const outcome = getAuthenticationOutcome(error);

            // Anything other than success leaves the user unauthenticated, so later entry
            // points must re-prompt even inside the lastAccessed window.
            if (config) {
                config.authenticated = false;
            }

            logDebug('SecurityManager: Authentication attempt did not succeed', {outcome, reason: getFullErrorMessage(error)});

            return outcome === AuthenticationOutcome.Failed ? 'failed' : 'interrupted';
        }
    };

    /**
     * Handles biometric authentication.
     */
    authenticateWithBiometrics = async (server: string, siteName?: string) => {
        if (this.isCheckingBiometrics) {
            logDebug('SecurityManager: Biometric check already in progress, skipping');
            return true;
        }

        if (this.isAuthenticationHandledByEmm()) {
            return true;
        }

        const config = this.getServerConfig(server);
        if (!config && !siteName) {
            return true;
        }

        this.isCheckingBiometrics = true;

        const locale = DEFAULT_LOCALE;

        try {
            // Unbounded: every iteration needs a Retry tap, and the only alternative on a
            // final attempt would be logging out a user who never failed to authenticate.
            /* eslint-disable no-await-in-loop */
            for (;;) {
                const outcome = await this.runAuthenticationAttempt(server, config, siteName, locale);

                if (outcome === 'success') {
                    this.backgroundSince = 0;
                    this.isCheckingBiometrics = false;
                    return true;
                }

                // Alerts resolve only on a button press, so the gate stays open while one
                // is on screen.
                if (outcome === 'notSecured') {
                    await showNotSecuredAlert(server, siteName, locale);
                    this.isCheckingBiometrics = false;
                    return false;
                }

                if (outcome === 'failed') {
                    await showBiometricFailureAlert(server, this.shouldBlurOnAuthenticate(server), siteName, locale);
                    this.isCheckingBiometrics = false;
                    return false;
                }

                const choice = await showAuthenticationInterruptedAlert(server, siteName || config?.siteName, locale);
                if (choice !== 'retry') {
                    this.isCheckingBiometrics = false;
                    return false;
                }
            }
        } catch (error) {
            // Never leave the gate latched, or every future prompt is blocked.
            this.isCheckingBiometrics = false;
            logError('SecurityManager.authenticateWithBiometrics', getFullErrorMessage(error));
            return false;
        }
    };

    /**
     * Sets the screen capture policy for the given server.
     */
    setScreenCapturePolicy = (server: string) => {
        if (this.isScreenshotProtectionHandledByEmm()) {
            return;
        }

        Emm.enableBlurScreen(this.isScreenCapturePrevented(server));
    };
}

const SecurityManager = new SecurityManagerSingleton();
export default SecurityManager;
