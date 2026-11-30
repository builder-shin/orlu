// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useCallback, useEffect, useState} from 'react';
import {DeviceEventEmitter} from 'react-native';
import {useSafeAreaInsets} from 'react-native-safe-area-context';

import {noteComposerEdit} from '@actions/local/submitted_draft';
import {fetchGroupMessageMembersCommonTeams} from '@actions/remote/channel';
import Autocomplete from '@components/autocomplete';
import {Events} from '@constants';
import {useServerUrl} from '@context/server';
import {useAutocompleteDefaultAnimatedValues} from '@hooks/autocomplete';
import {useDefaultHeaderHeight} from '@hooks/header';

import Archived from './archived';
import DraftHandler from './draft_handler';
import ReadOnly from './read_only';
import RestrictedDM from './restricted_dm';

import type {AvailableScreens} from '@typings/screens/navigation';

const AUTOCOMPLETE_ADJUST = -5;
type Props = {
    testID?: string;
    canPost: boolean;
    channelId: string;
    channelIsArchived?: boolean;
    channelIsReadOnly: boolean;
    channelTeamId?: string; // team of a D/G channel; '' for bot DMs and other channel types
    deactivatedChannel: boolean;
    files?: FileInfo[];
    isSearch?: boolean;
    message?: string;
    rootId?: string;
    containerHeight: number;
    isChannelScreen: boolean;
    canShowPostPriority?: boolean;
    location: AvailableScreens;
    onPostCreated?: (postId: string) => void;
    portalName?: string;
}

function PostDraft({
    testID,
    canPost,
    channelId,
    channelIsArchived,
    channelIsReadOnly,
    channelTeamId,
    deactivatedChannel,
    files,
    isSearch,
    message = '',
    rootId = '',
    containerHeight,
    isChannelScreen,
    canShowPostPriority,
    location,
    onPostCreated,
    portalName,
}: Props) {
    const [value, setValue] = useState(message);
    const [cursorPosition, setCursorPosition] = useState(message.length);
    const [postInputTop, setPostInputTop] = useState(0);
    const [isFocused, setIsFocused] = useState(false);
    const headerHeight = useDefaultHeaderHeight();
    const serverUrl = useServerUrl();
    const {bottom} = useSafeAreaInsets();

    const editValue = useCallback<React.Dispatch<React.SetStateAction<string>>>((next) => {
        noteComposerEdit(serverUrl, channelId, rootId);
        setValue(next);
    }, [serverUrl, channelId, rootId]);
    const onDraftSent = useCallback((sent: {serverUrl: string; channelId: string; rootId: string; message: string}) => {
        if (sent.serverUrl === serverUrl && sent.channelId === channelId && sent.rootId === rootId) {
            setValue((text) => (text === sent.message ? '' : text));
        }
    }, [serverUrl, channelId, rootId]);
    useEffect(() => {
        const listener = DeviceEventEmitter.addListener(Events.DRAFT_SEND_CONFIRMED, onDraftSent);
        return () => listener.remove();
    }, [onDraftSent]);

    // A team DM is read-only once any member has left its team. While pending or on error, keep the input (the server enforces).
    const [leftTeam, setLeftTeam] = useState(false);
    useEffect(() => {
        setLeftTeam(false);
        if (!channelTeamId || !channelId) {
            return undefined;
        }
        let cancelled = false;
        fetchGroupMessageMembersCommonTeams(serverUrl, channelId).then((res) => {
            if (!cancelled && res.teams) {
                setLeftTeam(!res.teams.map((t) => t.id).includes(channelTeamId)); // eslint-disable-line max-nested-callbacks
            }
        });
        return () => {
            cancelled = true;
        };
    }, [serverUrl, channelId, channelTeamId]);

    // Update draft in case we switch channels or threads
    useEffect(() => {
        setValue(message);
        setCursorPosition(message.length);

        // message is intentionally excluded — including it would reset the input on every parent re-render,
        // overwriting what the user is currently typing. We only want to reset when switching channels/threads.
        //eslint-disable-next-line react-hooks/exhaustive-deps
    }, [channelId, rootId]);

    const autocompletePosition = (postInputTop - bottom) + AUTOCOMPLETE_ADJUST;
    const autocompleteAvailableSpace = containerHeight - autocompletePosition - (isChannelScreen ? headerHeight : 0);
    const [animatedAutocompletePosition, animatedAutocompleteAvailableSpace] = useAutocompleteDefaultAnimatedValues(autocompletePosition, autocompleteAvailableSpace);

    if (channelIsArchived || deactivatedChannel) {
        const archivedTestID = `${testID}.archived`;

        return (
            <Archived
                testID={archivedTestID}
                deactivated={deactivatedChannel}
                location={location}
            />
        );
    }

    if (leftTeam) {
        return <RestrictedDM testID={`${testID}.restricted_dm`}/>;
    }

    if (channelIsReadOnly || !canPost) {
        const readOnlyTestID = `${testID}.read_only`;

        return (
            <ReadOnly
                testID={readOnlyTestID}
            />
        );
    }

    const draftHandler = (
        <DraftHandler
            testID={testID}
            channelId={channelId}
            cursorPosition={cursorPosition}
            files={files}
            rootId={rootId}
            canShowPostPriority={canShowPostPriority}
            updateCursorPosition={setCursorPosition}
            updatePostInputTop={setPostInputTop}
            updateValue={editValue}
            value={value}
            setIsFocused={setIsFocused}
            onPostCreated={onPostCreated}
            location={location}
        />
    );

    const autoComplete = isFocused ? (
        <Autocomplete
            position={animatedAutocompletePosition}
            updateValue={editValue}
            rootId={rootId}
            channelId={channelId}
            cursorPosition={cursorPosition}
            value={value}
            isSearch={isSearch}
            shouldDirectlyReact={!Boolean(files?.length)}
            availableSpace={animatedAutocompleteAvailableSpace}
            usePortal={true}
            portalName={portalName}
        />
    ) : null;

    return (
        <>
            {draftHandler}
            {autoComplete}
        </>
    );
}

export default PostDraft;
