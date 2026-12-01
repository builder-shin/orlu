// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {useManagedConfig} from '@orlu/react-native-emm';
import {useNavigation} from 'expo-router';
import React, {useCallback, useEffect, useState} from 'react';
import {defineMessage, useIntl} from 'react-intl';
import {Alert, BackHandler, View} from 'react-native';
import {KeyboardAwareScrollView} from 'react-native-keyboard-controller';
import Animated from 'react-native-reanimated';
import urlParse from 'url-parse';

import {doPing} from '@actions/remote/general';
import {fetchConfigAndLicense} from '@actions/remote/systems';
import LocalConfig from '@assets/config.json';
import AppVersion from '@components/app_version';
import Loading from '@components/loading';
import {Launch, DeepLink} from '@constants';
import useDidMount from '@hooks/did_mount';
import {useScreenTransitionAnimation} from '@hooks/screen_transition_animation';
import {getServerCredentials} from '@init/credentials';
import PushNotifications from '@init/push_notifications';
import NetworkManager from '@managers/network_manager';
import SecurityManager from '@managers/security_manager';
import {getServerByDisplayName, getServerByIdentifier} from '@queries/app/servers';
import Background from '@screens/background';
import {navigateBack, navigateToScreen} from '@screens/navigation';
import EphemeralStore from '@store/ephemeral_store';
import {getErrorMessage, preauthSecretInvalidMessage} from '@utils/errors';
import {canReceiveNotifications} from '@utils/push_proxy';
import {getLoginScreen, loginOptions} from '@utils/server';
import {changeOpacity, makeStyleSheetFromTheme} from '@utils/theme';
import {checkFixedServerUrl, getServerUrlAfterRedirect, isValidUrl, normalizeServerBaseUrl, sanitizeUrl} from '@utils/url';

import ServerForm from './form';
import ServerHeader from './header';

import type {DeepLinkWithData, LaunchProps} from '@typings/launch';

interface ServerProps extends LaunchProps {
    animated?: boolean;
    isModal?: boolean;
    theme: Theme;
}

type ConnectionMode = 'fixed' | 'discover' | 'retryHttp';

function getLinkedServerUrl(link?: DeepLinkWithData) {
    const base = link?.data?.serverUrl;
    const sourceUrl = link?.url?.replace(/^orlu:\/\//i, 'https://');
    if (!base || !sourceUrl || !isValidUrl(sourceUrl)) {
        return undefined;
    }

    try {
        const source = new URL(sourceUrl);
        if (source.username || source.password) {
            return undefined;
        }

        // The parser supplies the server base without its scheme or the in-app route.
        const target = normalizeServerBaseUrl(isValidUrl(base) ? base : `${source.protocol}//${base}`);
        if (target === source.origin || target?.startsWith(source.origin + '/')) {
            return target;
        }
    } catch {
        // Invalid links have no automatic connection target.
    }
    return undefined;
}

let cancelPing: undefined | (() => void);

const defaultServerUrlMessage = defineMessage({
    id: 'mobile.server_url.empty',
    defaultMessage: 'Please enter a valid server URL',
});

const getStyleSheet = makeStyleSheetFromTheme((theme: Theme) => ({
    appInfo: {
        color: changeOpacity(theme.centerChannelColor, 0.56),
    },
    appVersionContainer: {
        alignItems: 'center',
        paddingHorizontal: 20,
        marginTop: 24,
    },
    flex: {
        flex: 1,
    },
    loading: {
        flex: 1,
        alignItems: 'center',
        justifyContent: 'center',
    },
    scrollContainer: {
        alignItems: 'center',
        flexGrow: 1,
        justifyContent: 'center',
    },
}));

const Server = ({
    animated,
    displayName: defaultDisplayName,
    extra,
    isModal,
    launchType,
    launchError,
    serverUrl: defaultServerUrl,
    theme,
}: ServerProps) => {
    const navigation = useNavigation();
    const intl = useIntl();
    const managedConfig = useManagedConfig<ManagedConfig>();
    const [connecting, setConnecting] = useState(false);
    const [displayName, setDisplayName] = useState<string>('');
    const [buttonDisabled, setButtonDisabled] = useState(true);
    const [preauthSecret, setPreauthSecret] = useState<string>('');
    const [url, setUrl] = useState<string>('');
    const [displayNameError, setDisplayNameError] = useState<string | undefined>();
    const [urlError, setUrlError] = useState<string | undefined>();
    const [preauthSecretError, setPreauthSecretError] = useState<string | undefined>();
    const [showAdvancedOptions, setShowAdvancedOptions] = useState<boolean>(false);
    const styles = getStyleSheet(theme);
    const {formatMessage} = intl;
    const disableServerUrl = Boolean(managedConfig?.allowOtherServers === 'false' && managedConfig?.serverUrl);
    const additionalServer = launchType === Launch.AddServerFromDeepLink || launchType === Launch.AddServer;
    const fromDeepLink = launchType === Launch.DeepLink || launchType === Launch.AddServerFromDeepLink;
    const deepLink = fromDeepLink ? extra as DeepLinkWithData | undefined : undefined;
    const linkedUrl = getLinkedServerUrl(deepLink);

    // orlu: 사내 서버 하나만 쓴다. 입력 화면 없이 DefaultServerUrl에 연결해 로그인 화면으로 바꾼다
    const lockedServer = LocalConfig.LockServerUrl && !additionalServer;

    const animatedStyles = useScreenTransitionAnimation(animated);

    useEffect(() => {
        let serverName: string | undefined = defaultDisplayName || managedConfig?.serverName || LocalConfig.DefaultServerName;
        const suggestedUrl = defaultServerUrl && defaultServerUrl === deepLink?.data?.serverUrl ? linkedUrl : defaultServerUrl;
        let serverUrl: string | undefined = suggestedUrl || managedConfig?.serverUrl || LocalConfig.DefaultServerUrl;
        let autoconnect = managedConfig?.allowOtherServers === 'false' || LocalConfig.AutoSelectServerUrl || lockedServer;

        if (fromDeepLink) {
            if (managedConfig.serverUrl) {
                const matchesPolicy = Boolean(linkedUrl && linkedUrl === normalizeServerBaseUrl(managedConfig.serverUrl));
                autoconnect = !launchError && managedConfig.allowOtherServers === 'false' && matchesPolicy;
                if (!matchesPolicy || launchError) {
                    Alert.alert('', intl.formatMessage({
                        id: 'mobile.server_url.deeplink.emm.denied',
                        defaultMessage: 'This app is controlled by an EMM and the DeepLink server url does not match the EMM allowed server',
                    }));
                }
            } else {
                autoconnect = !launchError;
                serverUrl = linkedUrl;
            }
        } else if (launchType === Launch.AddServer) {
            serverName = defaultDisplayName;
            serverUrl = defaultServerUrl;
        }

        if (serverUrl) {
            if (lockedServer || disableServerUrl) {
                serverUrl = managedConfig?.serverUrl || LocalConfig.DefaultServerUrl;
            }
            setUrl(serverUrl);
        }

        if (serverName) {
            setDisplayName(serverName);
        }

        if (serverUrl && serverName && autoconnect) {
            // If no other servers are allowed or the local config for AutoSelectServerUrl is set, attempt to connect
            handleConnect(serverUrl);
        }

        // We only want to handle connect when a smaller set of variables change
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [managedConfig?.allowOtherServers, managedConfig?.serverUrl, managedConfig?.serverName, defaultServerUrl, fromDeepLink, linkedUrl]);

    useEffect(() => {
        // 서버가 고정이면 주소를 고칠 수 없으니, 오류가 나도 '연결'로 다시 시도할 수 있게 둔다
        if (url && displayName && (lockedServer || (!urlError && !preauthSecretError))) {
            setButtonDisabled(false);
        } else {
            setButtonDisabled(true);
        }
    }, [url, displayName, urlError, preauthSecretError, lockedServer]);

    useEffect(() => {
        const unsubscribe = navigation.addListener('beforeRemove', (e) => {
            if (e.data.action.type === 'POP' || e.data.action.type === 'GO_BACK') {
                if (url) {
                    NetworkManager.invalidateClient(url);
                }
            }
        });

        return unsubscribe;
    }, [navigation, url]);

    useDidMount(() => {
        const backHandler = BackHandler.addEventListener('hardwareBackPress', () => {
            if (LocalConfig.ShowOnboarding && animated) {
                navigateBack();
                return true;
            }

            if (isModal) {
                navigateBack();
                return true;
            }

            return false;
        });

        const registerTimeout = setTimeout(() => {
            PushNotifications.registerIfNeeded();
        }, 500);

        return () => {
            backHandler.remove();
            clearTimeout(registerTimeout);
        };
    });

    const displayLogin = (serverUrl: string, config: ClientConfig, license: ClientLicense) => {
        const {enabledSSOs, hasLoginForm, ssoOptions} = loginOptions(config, license);
        const {screen, ssoType} = getLoginScreen(enabledSSOs, hasLoginForm);
        const trimmedSecret = preauthSecret.trim();
        if (trimmedSecret) {
            // Not persisted until a session exists — keep out of Expo Router params.
            EphemeralStore.setPendingPreauthSecret(serverUrl, trimmedSecret);
        } else {
            EphemeralStore.clearPendingPreauthSecret(serverUrl);
        }
        const passProps = {
            config,
            extra,
            hasLoginForm,
            launchError,
            launchType,
            license,

            // Auto-connect runs before the displayName state update lands, so fall back to the configured name.
            serverDisplayName: displayName || LocalConfig.DefaultServerName,
            serverUrl,
            ssoOptions,
            ssoType,
            theme,
            isModal,
        };

        // if deeplink is of type server removing the deeplink info on new login
        if (extra?.type === DeepLink.Server) {
            passProps.extra = undefined;
            passProps.launchType = Launch.Normal;
        }

        // 서버가 고정이면 로그인 화면이 서버 화면을 대신해, 뒤로 가도 서버 화면이 나오지 않는다
        navigateToScreen(screen, passProps, lockedServer);
        setConnecting(false);
        setButtonDisabled(false);
        setUrl(serverUrl);
    };

    const handleConnect = async (autoUrl?: string) => {
        if (buttonDisabled && !autoUrl) {
            return;
        }

        if (connecting && cancelPing) {
            cancelPing();
            return;
        }

        const selectedUrl = autoUrl ?? url;
        const fixed = Boolean(autoUrl || lockedServer || disableServerUrl || (linkedUrl && linkedUrl === selectedUrl));
        const serverUrl = fixed ? normalizeServerBaseUrl(selectedUrl) : selectedUrl;
        if (!serverUrl?.trim()) {
            setUrlError(formatMessage(defaultServerUrlMessage));
            return;
        }

        if (!isServerUrlValid(serverUrl)) {
            return;
        }

        if (displayNameError) {
            setDisplayNameError(undefined);
        }

        if (urlError) {
            setUrlError(undefined);
        }

        const server = await getServerByDisplayName(displayName);
        const credentials = await getServerCredentials(serverUrl);
        if (server && server.lastActiveAt > 0 && credentials?.token) {
            setButtonDisabled(true);
            setDisplayNameError(formatMessage({
                id: 'mobile.server_name.exists',
                defaultMessage: 'You are using this name for another server.',
            }));
            setConnecting(false);
            return;
        }

        pingServer(serverUrl, fixed ? 'fixed' : 'discover');
    };

    const handleDisplayNameTextChanged = useCallback((text: string) => {
        setDisplayName(text);
        setDisplayNameError(undefined);
    }, []);

    const handleUrlTextChanged = useCallback((text: string) => {
        setUrlError(undefined);
        setUrl(text);
    }, []);

    const handlePreauthSecretTextChanged = useCallback((text: string) => {
        setPreauthSecret(text);

        // Clear any connection errors when preauth secret is modified
        if (urlError) {
            setUrlError(undefined);
        }
        if (preauthSecretError) {
            setPreauthSecretError(undefined);
        }
    }, [urlError, preauthSecretError]);

    const isServerUrlValid = (serverUrl?: string) => {
        const testUrl = sanitizeUrl(serverUrl ?? url);
        if (!isValidUrl(testUrl)) {
            setUrlError(intl.formatMessage({
                id: 'mobile.server_url.invalid_format',
                defaultMessage: 'URL must start with http:// or https://',
            }));
            return false;
        }
        return true;
    };

    // If the URL has a path (e.g. a pasted channel URL), retry with the last path
    // segment stripped so we fall back to the server's base URL.
    const retryWithBaseUrl = (currentUrl: string) => {
        if (urlParse(currentUrl).pathname === '/') {
            return false;
        }
        pingServer(currentUrl.substring(0, currentUrl.lastIndexOf('/')), 'discover');
        return true;
    };

    const pingServer = async (pingUrl: string, mode: ConnectionMode) => {
        let canceled = false;
        setConnecting(true);
        cancelPing = () => {
            canceled = true;
            setConnecting(false);
            cancelPing = undefined;
        };

        const secret = preauthSecret.trim() || undefined;
        const fixed = mode === 'fixed';
        const request = fixed ? checkFixedServerUrl(pingUrl, secret) : getServerUrlAfterRedirect(pingUrl, mode === 'retryHttp', secret);
        const {url: serverBaseUrl, error}: {url?: string; error?: unknown} = await request;
        if (canceled) {
            return;
        }
        if (!serverBaseUrl) {
            cancelPing();
            if (mode === 'discover') {
                const nurl = pingUrl.replace('https:', 'http:');
                pingServer(nurl, 'retryHttp');
            } else {
                setUrlError(fixed ? formatMessage({
                    id: 'mobile.server.validation.error',
                    defaultMessage: 'Unable to validate server. Please check your connection and try again.',
                }) : getErrorMessage(error, intl));
                setButtonDisabled(true);
                setConnecting(false);
            }
            return;
        }
        const result = await doPing(
            serverBaseUrl,
            true, // verifyPushProxy
            managedConfig?.timeout ? parseInt(managedConfig?.timeout, 10) : undefined, // timeoutInterval
            secret,
        );

        if (canceled) {
            return;
        }

        if (result.error) {
            if (result.isPreauthError) {
                setPreauthSecretError(intl.formatMessage(preauthSecretInvalidMessage));
                setShowAdvancedOptions(true);
            } else {
                setUrlError(getErrorMessage(result.error, intl));
            }
            setButtonDisabled(true);
            setConnecting(false);
            return;
        }

        // NOTE: canReceiveNotifications is deferred until AFTER displayLogin (below).
        // Calling it here presents a UIAlertController on the server screen while
        // the connect flow continues in parallel; on iOS 26.x the subsequent
        // Navigation.push to LoginScreen races with the still-visible alert and
        // occasionally loses the push, leaving the user stranded on the server
        // screen. Capturing the verification token here and firing the alert
        // post-navigation eliminates the race — the alert then renders over the
        // login screen, which is non-blocking because the RN-Navigation transition
        // has already completed.
        const pushProxyVerification = result.canReceiveNotifications as string;

        const data = await fetchConfigAndLicense(serverBaseUrl, true);
        if (canceled) {
            return;
        }

        if (data.error) {
            if (!fixed && retryWithBaseUrl(serverBaseUrl)) {
                return;
            }
            setButtonDisabled(true);
            setUrlError(getErrorMessage(data.error, intl));
            setConnecting(false);
            return;
        }

        if (!data.config?.DiagnosticId) {
            if (!fixed && retryWithBaseUrl(serverBaseUrl)) {
                return;
            }
            setUrlError(formatMessage({
                id: 'mobile.diagnostic_id.empty',
                defaultMessage: 'A DiagnosticId value is missing for this server. Contact your system admin to review this value and restart the server.',
            }));
            setConnecting(false);
            return;
        }

        if (data.config.MobileJailbreakProtection === 'true') {
            const isJailbroken = await SecurityManager.isDeviceJailbroken(serverBaseUrl, data.config.SiteName);
            if (isJailbroken) {
                setConnecting(false);
                return;
            }
        }

        if (data.config.MobileEnableBiometrics === 'true') {
            const biometricsResult = await SecurityManager.authenticateWithBiometrics(serverBaseUrl, data.config.SiteName);
            if (!biometricsResult) {
                setConnecting(false);
                return;
            }
        }

        const server = await getServerByIdentifier(data.config.DiagnosticId);
        const credentials = await getServerCredentials(serverBaseUrl);
        setConnecting(false);

        if (server && server.lastActiveAt > 0 && credentials?.token) {
            setButtonDisabled(true);
            setUrlError(formatMessage({
                id: 'mobile.server_identifier.exists',
                defaultMessage: 'You are already connected to this server.',
            }));
            return;
        }

        displayLogin(serverBaseUrl, data.config!, data.license!);

        // Fire the push-proxy verification alert AFTER the RNN transition to
        // LoginScreen has FULLY settled. We use setTimeout (not
        // InteractionManager.runAfterInteractions) because RN-Navigation's
        // Navigation.push is a native-side operation that is NOT tracked by the
        // JS-side InteractionManager — runAfterInteractions would fire immediately
        // (before the native push completes) and the UIAlertController would still
        // present on the server screen.
        //
        // This prevents the iOS 26.x race where a UIAlertController presented on
        // the server screen blocks or drops the subsequent Navigation.push,
        // leaving the user stranded on the server screen. Acknowledgement
        // persistence (via the Okay button callback in handleAlertResponse) is
        // unaffected — the alert still targets the same serverUrl, it just
        // renders on the login screen instead of the server screen.
        setTimeout(() => {
            canReceiveNotifications(serverBaseUrl, pushProxyVerification, intl);
        }, 1000);
    };

    // shortcut: 탈옥 차단·생체 인증 실패는 오류 문구 없이 끝나 로딩이 계속된다. 서버에서 그 기능을 켜면 처리해야 한다
    if (lockedServer && !urlError && !preauthSecretError && !displayNameError) {
        return (
            <View
                style={styles.flex}
                testID='server.screen'
            >
                <Background theme={theme}/>
                <Loading
                    containerStyle={styles.loading}
                    size='large'
                    themeColor='buttonBg'
                />
            </View>
        );
    }

    return (
        <View
            style={styles.flex}
            testID='server.screen'
        >
            <Background theme={theme}/>
            <Animated.View
                key={'server_content'}
                style={[styles.flex, animatedStyles]}
            >
                <KeyboardAwareScrollView
                    bounces={false}
                    contentContainerStyle={styles.scrollContainer}
                    bottomOffset={62}
                    keyboardDismissMode='on-drag'
                    keyboardShouldPersistTaps='handled'
                    scrollToOverflowEnabled={true}
                    style={styles.flex}
                    mode='layout'
                >
                    <ServerHeader
                        additionalServer={additionalServer}
                        theme={theme}
                    />
                    <ServerForm
                        autoFocus={additionalServer}
                        buttonDisabled={buttonDisabled}
                        connecting={connecting}
                        displayName={displayName}
                        displayNameError={displayNameError}
                        disableServerUrl={disableServerUrl || lockedServer}
                        handleConnect={handleConnect}
                        handleDisplayNameTextChanged={handleDisplayNameTextChanged}
                        handlePreauthSecretTextChanged={handlePreauthSecretTextChanged}
                        handleUrlTextChanged={handleUrlTextChanged}
                        preauthSecret={preauthSecret}
                        preauthSecretError={preauthSecretError}
                        setShowAdvancedOptions={setShowAdvancedOptions}
                        showAdvancedOptions={showAdvancedOptions}
                        theme={theme}
                        url={url}
                        urlError={urlError}
                    />
                    <View style={styles.appVersionContainer}>
                        <AppVersion
                            textStyle={styles.appInfo}
                            isWrapped={false}
                        />
                    </View>
                </KeyboardAwareScrollView>
            </Animated.View>
        </View>
    );
};

export default Server;
