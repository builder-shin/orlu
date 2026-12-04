export type Theme = {
    sidebarBg: string;
    sidebarText: string;
    sidebarUnreadText: string;
    sidebarTextHoverBg: string;
    sidebarTextActiveBorder: string;
    sidebarTextActiveColor: string;
    sidebarHeaderBg: string;
    sidebarTeamBarBg: string;
    sidebarHeaderTextColor: string;
    onlineIndicator: string;
    awayIndicator: string;
    dndIndicator: string;
    mentionBg: string;
    mentionColor: string;
    centerChannelBg: string;
    centerChannelColor: string;
    newMessageSeparator: string;
    linkColor: string;
    buttonBg: string;
    buttonColor: string;
    errorTextColor: string;
    mentionHighlightBg: string;
    mentionHighlightLink: string;
    codeTheme: string;
    isUsingSystemTheme: boolean;
};
export type PopoutViewProps = {
    titleTemplate?: string;
    isRHS?: boolean;
};
export type SessionAttributeField = {
    name: string;
    type: string;
    attrs: {
        enabled: boolean;
        ttl_seconds: number;
        grace_period_seconds: number;
        platforms: string[];
    };
};
export type DesktopAPI = {
    isDev: () => Promise<boolean>;
    getAppInfo: () => Promise<{
        name: string;
        version: string;
    }>;
    reactAppInitialized: () => void;
    setSessionExpired: (isExpired: boolean) => void;
    onUserActivityUpdate: (listener: (userIsActive: boolean, idleTime: number, isSystemEvent: boolean) => void) => () => void;
    onLogin: () => void;
    onLogout: () => void;
    invalidateSessionAttributeManifest: () => void;
    resendSessionAttributes: () => void;
    updateSessionAttribute: (field: SessionAttributeField) => void;
    sendNotification: (title: string, body: string, channelId: string, teamId: string, url: string, silent: boolean, soundName: string) => Promise<{
        status: string;
        reason?: string;
        data?: string;
    }>;
    onNotificationClicked: (listener: (channelId: string, teamId: string, url: string) => void) => () => void;
    setUnreadsAndMentions: (isUnread: boolean, mentionCount: number) => void;
    requestBrowserHistoryStatus: () => Promise<{
        canGoBack: boolean;
        canGoForward: boolean;
    }>;
    onBrowserHistoryStatusUpdated: (listener: (canGoBack: boolean, canGoForward: boolean) => void) => () => void;
    onBrowserHistoryPush: (listener: (pathName: string) => void) => () => void;
    sendBrowserHistoryPush: (path: string) => void;
    updateTheme: (theme: Theme) => void;
    getDarkMode: () => Promise<boolean>;
    onDarkModeChanged: (listener: (darkMode: boolean) => void) => () => void;
    onSendMetrics: (listener: (metricsMap: Map<string, {
        cpu?: number;
        memory?: number;
    }>) => void) => () => void;
    unregister: (channel: string) => void;
    closeWindow: () => void;
    openNotificationSettings?: () => void;
    canPopout: () => Promise<boolean>;
    openPopout: (path: string, props: PopoutViewProps) => Promise<string>;
    canUsePopoutOption: (optionName: string) => Promise<boolean>;
    sendToParent: (channel: string, ...args: unknown[]) => void;
    onMessageFromParent: (listener: (channel: string, ...args: unknown[]) => void) => () => void;
    sendToPopout: (id: string, channel: string, ...args: unknown[]) => void;
    onMessageFromPopout: (listener: (id: string, channel: string, ...args: unknown[]) => void) => () => void;
    onPopoutClosed: (listener: (id: string) => void) => () => void;
    updatePopoutTitleTemplate: (titleTemplate: string) => void;
};
