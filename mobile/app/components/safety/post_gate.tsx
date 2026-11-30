// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useEffect, useState, type ReactNode} from 'react';
import {useIntl} from 'react-intl';

import {refreshUserBlocks} from '@actions/remote/user_blocks';
import Button from '@components/button';
import FormattedText from '@components/formatted_text';
import {GalleryPostContext} from '@context/gallery_access';
import {useServerUrl} from '@context/server';
import {useTheme} from '@context/theme';
import DatabaseManager from '@database/manager';
import {useUserBlocks} from '@hooks/user_blocks';
import {observeChannel} from '@queries/servers/channel';

import messages from './messages';

type Mode = 'visible' | 'blocked' | 'checking' | 'error';

function HiddenMessage({children}: {children: ReactNode}) {
    const [revealed, setRevealed] = useState(false);
    const theme = useTheme();
    const intl = useIntl();
    if (revealed) {
        return <>{children}</>;
    }
    return (
        <>
            <FormattedText {...messages.hidden}/>
            <Button
                theme={theme}
                text={intl.formatMessage(messages.reveal)}
                emphasis='tertiary'
                onPress={() => setRevealed(true)}
            />
        </>
    );
}

export function PostVisibility({mode, children}: {mode: Mode; children: ReactNode}) {
    const serverUrl = useServerUrl();
    const theme = useTheme();
    const intl = useIntl();
    if (mode === 'visible') {
        return <>{children}</>;
    }
    if (mode === 'blocked') {
        return <HiddenMessage>{children}</HiddenMessage>;
    }
    if (mode === 'error') {
        return (
            <Button
                theme={theme}
                text={intl.formatMessage(messages.syncFailed) + ' ' + intl.formatMessage(messages.retry)}
                onPress={() => refreshUserBlocks(serverUrl)}
            />
        );
    }
    return <FormattedText {...messages.checking}/>;
}

export default function SafetyPostGate({
    authorId,
    channelId,
    postId,
    children,
    hiddenAction,
}: {
    hiddenAction?: ReactNode;
    authorId?: string;
    channelId?: string;
    postId?: string;
    children: ReactNode;
}) {
    const serverUrl = useServerUrl();
    const state = useUserBlocks();
    const database = DatabaseManager.serverDatabases[serverUrl]?.database;
    const [direct, setDirect] = useState<{database: typeof database; channelId: string}>();
    const allowed =
        Boolean(state.owner && authorId === state.owner) ||
        (state.status === 'ready' && (!state.ids.length || Boolean(authorId && !state.ids.includes(authorId))));
    useEffect(() => {
        if (allowed || !database || !channelId) {
            return undefined;
        }
        const sub = observeChannel(database, channelId).subscribe((channel) => {
            setDirect(channel?.type === 'D' ? {database, channelId} : undefined);
        });
        return () => sub.unsubscribe();
    }, [allowed, database, channelId]);

    let mode: Mode = 'visible';
    if (!allowed && !(direct && direct.database === database && direct.channelId === channelId)) {
        if (state.status === 'error') {
            mode = 'error';
        } else if (state.status !== 'ready' || !authorId) {
            mode = 'checking';
        } else {
            mode = 'blocked';
        }
    }
    return (
        <>
            <PostVisibility
                key={JSON.stringify([serverUrl, state.owner, postId, authorId])}
                mode={mode}
            >
                <GalleryPostContext.Provider value={{authorId, channelId, postId, revealedFor: mode === 'blocked' ? state : undefined}}>
                    {children}
                </GalleryPostContext.Provider>
            </PostVisibility>
            {mode !== 'visible' && hiddenAction}
        </>
    );
}
