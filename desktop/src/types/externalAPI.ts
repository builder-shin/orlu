// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

export interface ExternalAPI {
    createListener(event: 'user-activity-update', listener: (
        userIsActive: boolean,
        idleTime: number,
        isSystemEvent: boolean,
    ) => void): () => void;
    createListener(event: 'notification-clicked', listener: (
        channelId: string,
        teamId: string,
        url: string,
    ) => void): () => void;
    createListener(event: 'browser-history-status-updated', listener: (
        canGoBack: boolean,
        canGoForward: boolean,
    ) => void): () => void;
    createListener(event: 'browser-history-push', listener: (path: string) => void): () => void;
    createListener(event: 'metrics-send', listener: (metricsMap: Map<string, {cpu?: number; memory?: number}>) => void): () => void;
    createListener(event: 'dark-mode-change', listener: (darkMode: boolean) => void): () => void;
    createListener(event: 'message-from-parent', listener: (channel: string, ...args: unknown[]) => void): () => void;
    createListener(event: 'message-from-popout', listener: (id: string, channel: string, ...args: unknown[]) => void): () => void;
    createListener(event: 'popout-closed', listener: (id: string) => void): () => void;
}
