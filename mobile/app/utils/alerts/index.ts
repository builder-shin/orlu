// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import Emm from '@orlu/react-native-emm';
import {defineMessages} from 'react-intl';
import {Alert, Platform, type AlertButton} from 'react-native';

import {switchToServer} from '@actions/app/server';
import {logout} from '@actions/remote/session';
import DatabaseManager from '@database/manager';
import {DEFAULT_LOCALE, getLocalizedMessage} from '@i18n';
import {getServerCredentials} from '@init/credentials';
import {queryAllActiveServers} from '@queries/app/servers';
import {getConfigValue} from '@queries/servers/system';
import {getFullErrorMessage} from '@utils/errors';
import {logError} from '@utils/log';

export const messages = defineMessages({
    not_secured_vendor_ios: {
        id: 'mobile.managed.not_secured.ios.vendor',
        defaultMessage: 'This device must be secured with biometrics or passcode to use {vendor}.\n\nGo to Settings > Face ID & Passcode.',
    },
    not_secured_vendor_android: {
        id: 'mobile.managed.not_secured.android.vendor',
        defaultMessage: 'This device must be secured with a screen lock to use {vendor}.',
    },
    not_secured_ios: {
        id: 'mobile.managed.not_secured.ios',
        defaultMessage: 'This device must be secured with biometrics or passcode to use orlu.\n\nGo to Settings > Face ID & Passcode.',
    },
    not_secured_android: {
        id: 'mobile.managed.not_secured.android',
        defaultMessage: 'This device must be secured with a screen lock to use orlu.',
    },
    blocked_by: {
        id: 'mobile.managed.blocked_by',
        defaultMessage: 'Blocked by {vendor}',
    },
    androidSettings: {
        id: 'mobile.managed.settings',
        defaultMessage: 'Go to settings',
    },
    securedBy: {
        id: 'mobile.managed.secured_by',
        defaultMessage: 'Secured by {vendor}',
    },
    logout: {
        id: 'mobile.managed.logout',
        defaultMessage: 'Logout',
    },
    switchServer: {
        id: 'mobile.managed.switch_server',
        defaultMessage: 'Switch server',
    },
    exit: {
        id: 'mobile.managed.exit',
        defaultMessage: 'Exit',
    },
    jailbreak: {
        id: 'mobile.managed.jailbreak',
        defaultMessage: 'Jailbroken or rooted devices are not trusted by {vendor}.',
    },
    biometric_failed: {
        id: 'mobile.managed.biometric_failed',
        defaultMessage: 'Biometric or Passcode authentication failed.',
    },
    retry: {
        id: 'mobile.managed.retry',
        defaultMessage: 'Retry',
    },
    auth_interrupted_message: {
        id: 'security_manager.auth_interrupted_message',
        defaultMessage: 'Authentication could not be completed. Please try again.',
    },
    okay: {
        id: 'security_manager.okay',
        defaultMessage: 'Okay',
    },
});

/**
 * Switches to the previous server.
 */
const goToPreviousServer = async (lastAccessedServer: string) => {
    // Switch to last accessed server
    if (lastAccessedServer) {
        await switchToServer(lastAccessedServer);
    }
};

/**
 * Builds the alert options for the alert.
 */
export const buildSecurityAlertOptions = async (
    server: string, locale: string,
    callback?: (value: boolean) => void,
    retryCallback?: () => void,
) => {
    const buttons: AlertButton[] = [];
    const hasSessionToServer = await getServerCredentials(server);

    const allServers = await queryAllActiveServers()?.fetch();
    const activeServer = await DatabaseManager.getActiveServerUrl();
    const otherServers = allServers?.filter((s) => s.url !== server).map((s) => s.url) || [];

    if (server && hasSessionToServer) {
        buttons.push({
            text: getLocalizedMessage(locale, messages.logout.id, messages.logout.defaultMessage),
            style: 'destructive',
            onPress: async () => {
                await logout(server, undefined);
                callback?.(true);
            },
        });
    }

    // Without a server every other server matches the filter above, which would offer a
    // managed user a way around the policy that just blocked them.
    if (server && otherServers.length > 0) {
        if (otherServers.length === 1 && otherServers[0] === activeServer) {
            buttons.push({
                text: getLocalizedMessage(locale, messages.okay.id, messages.okay.defaultMessage),
                style: 'cancel',
                onPress: () => {
                    callback?.(true);
                },
            });
        } else {
            buttons.push({
                text: getLocalizedMessage(locale, messages.switchServer.id, messages.switchServer.defaultMessage),
                style: 'cancel',
                onPress: () => {
                    goToPreviousServer(otherServers[0]);
                    callback?.(true);
                },
            });
        }
    }

    if (retryCallback && typeof retryCallback === 'function') {
        buttons.push({
            text: getLocalizedMessage(locale, messages.retry.id, messages.retry.defaultMessage),
            style: 'default',
            onPress: () => {
                // Cleanup first, so state from the previous attempt (e.g. blur) does not
                // survive into the retry.
                callback?.(true);
                retryCallback();
            },
        });
    }

    if (buttons.length === 0) {
        buttons.push({
            text: getLocalizedMessage(locale, messages.exit.id, messages.exit.defaultMessage),
            style: 'destructive',
            onPress: () => {
                Emm.exitApp();
            },
        });
    }

    return buttons;
};

/**
 * Shows an alert when the device is not trusted (jailbroken or rooted).
 */
export const showDeviceNotTrustedAlert = async (server: string, siteName: string | undefined, locale?: string) => {
    let serverSiteName;
    try {
        const {database} = DatabaseManager.getServerDatabaseAndOperator(server);
        serverSiteName = await getConfigValue(database, 'SiteName');
    } catch (error) {
        logError('showDeviceNotTrustedAlert: failed to get SiteName', getFullErrorMessage(error));
    }

    const resolvedLocale = locale || DEFAULT_LOCALE;
    const buttons = await buildSecurityAlertOptions(server, resolvedLocale);
    const securedBy = siteName || serverSiteName || 'orlu';

    Alert.alert(
        getLocalizedMessage(resolvedLocale, messages.blocked_by.id, messages.blocked_by.defaultMessage).replace('{vendor}', securedBy),
        getLocalizedMessage(resolvedLocale, messages.jailbreak.id, messages.jailbreak.defaultMessage).
            replace('{vendor}', securedBy),
        buttons,
        {cancelable: false},
    );
};

/**
 * Shows an alert when the device does not have biometrics or passcode set.
 */
export const showNotSecuredAlert = async (server: string, siteName: string | undefined, locale?: string, exitOnly = false) => {
    const buttons: AlertButton[] = [];
    let serverSiteName;
    if (server) {
        try {
            const {database} = DatabaseManager.getServerDatabaseAndOperator(server);
            serverSiteName = await getConfigValue(database, 'SiteName');
        } catch (error) {
            logError('showNotSecuredAlert: failed to get SiteName', getFullErrorMessage(error));
        }
    }

    const resolvedLocale = locale || DEFAULT_LOCALE;
    const securedBy = siteName || serverSiteName || 'orlu';

    let dismiss: () => void;
    const dismissed = new Promise<void>((resolve) => {
        dismiss = resolve;
    });

    if (Platform.OS === 'android') {
        buttons.push({
            text: getLocalizedMessage(resolvedLocale, messages.androidSettings.id, messages.androidSettings.defaultMessage),
            onPress: () => {
                Emm.openSecuritySettings();
                dismiss();
            },
        });
    }

    if (exitOnly) {
        buttons.push({
            text: getLocalizedMessage(resolvedLocale, messages.exit.id, messages.exit.defaultMessage),
            style: 'destructive',
            onPress: () => {
                dismiss();
                Emm.exitApp();
            },
        });
    } else {
        const alertButtons = await buildSecurityAlertOptions(server, resolvedLocale, () => dismiss());
        buttons.push(...alertButtons);
    }

    let message;
    if (serverSiteName || siteName) {
        const descriptor = Platform.select({ios: messages.not_secured_vendor_ios, default: messages.not_secured_vendor_android});
        message = getLocalizedMessage(resolvedLocale, descriptor.id, descriptor.defaultMessage).replace('{vendor}', securedBy);
    } else {
        const descriptor = Platform.select({ios: messages.not_secured_ios, default: messages.not_secured_android});
        message = getLocalizedMessage(resolvedLocale, descriptor.id, descriptor.defaultMessage);
    }

    Alert.alert(
        getLocalizedMessage(resolvedLocale, messages.blocked_by.id, messages.blocked_by.defaultMessage).replace('{vendor}', securedBy),
        message,
        buttons,
        {cancelable: false},
    );

    return dismissed;
};

/**
 * Shows an alert when biometric authentication fails.
 */
export const showBiometricFailureAlert = async (server: string, blurOnAuthenticate: boolean, siteName: string | undefined, locale?: string, retryCallback?: () => void) => {
    let serverSiteName;
    try {
        const {database} = DatabaseManager.getServerDatabaseAndOperator(server);
        serverSiteName = await getConfigValue(database, 'SiteName');
    } catch (error) {
        logError('showBiometricFailureAlert: failed to get SiteName', getFullErrorMessage(error));
    }

    const resolvedLocale = locale || DEFAULT_LOCALE;

    let dismiss: () => void;
    const dismissed = new Promise<void>((resolve) => {
        dismiss = resolve;
    });

    const buttons = await buildSecurityAlertOptions(server, resolvedLocale, () => {
        if (blurOnAuthenticate) {
            Emm.removeBlurEffect();
        }
        dismiss();
    }, retryCallback);
    const securedBy = siteName || serverSiteName || 'orlu';

    Alert.alert(
        getLocalizedMessage(resolvedLocale, messages.blocked_by.id, messages.blocked_by.defaultMessage).replace('{vendor}', securedBy),
        getLocalizedMessage(resolvedLocale, messages.biometric_failed.id, messages.biometric_failed.defaultMessage),
        buttons,
        {cancelable: false},
    );

    return dismissed;
};

/**
 * Shows an alert when authentication could not be attempted or was interrupted.
 *
 * Buttons are built here rather than via buildSecurityAlertOptions so that no destructive
 * option can appear: nobody failed authentication on this path, so the session must survive.
 */
export const showAuthenticationInterruptedAlert = async (server: string, siteName: string | undefined, locale?: string): Promise<'retry' | 'dismiss'> => {
    const resolvedLocale = locale || DEFAULT_LOCALE;
    const securedBy = siteName || 'orlu';

    const allServers = await queryAllActiveServers()?.fetch();
    const otherServers = allServers?.filter((s) => s.url !== server).map((s) => s.url) || [];

    return new Promise((resolve) => {
        const buttons: AlertButton[] = [];

        if (otherServers.length > 0) {
            buttons.push({
                text: getLocalizedMessage(resolvedLocale, messages.switchServer.id, messages.switchServer.defaultMessage),
                onPress: () => {
                    goToPreviousServer(otherServers[0]);
                    resolve('dismiss');
                },
            });
        }

        buttons.push({
            text: getLocalizedMessage(resolvedLocale, messages.exit.id, messages.exit.defaultMessage),
            style: 'destructive',
            onPress: () => {
                resolve('dismiss');
                Emm.exitApp();
            },
        });

        buttons.push({
            text: getLocalizedMessage(resolvedLocale, messages.retry.id, messages.retry.defaultMessage),
            style: 'default',
            onPress: () => resolve('retry'),
        });

        Alert.alert(
            getLocalizedMessage(resolvedLocale, messages.blocked_by.id, messages.blocked_by.defaultMessage).replace('{vendor}', securedBy),
            getLocalizedMessage(resolvedLocale, messages.auth_interrupted_message.id, messages.auth_interrupted_message.defaultMessage),
            buttons,
            {cancelable: false},
        );
    });
};
