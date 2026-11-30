// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {useCallback, useEffect, useMemo, useRef, useState} from 'react';
import {useIntl} from 'react-intl';
import {DeviceEventEmitter} from 'react-native';

import {getLoginGeneration} from '@actions/local/session/transition';
import {beginDraftSubmission} from '@actions/local/submitted_draft';
import {getChannelTimezones} from '@actions/remote/channel';
import {executeCommand, handleGotoLocation} from '@actions/remote/command';
import {createPost} from '@actions/remote/post';
import {handleReactionToLatestPost} from '@actions/remote/reactions';
import {createScheduledPost} from '@actions/remote/scheduled_post';
import {setStatus} from '@actions/remote/user';
import {Events, Screens} from '@constants';
import {NOTIFY_ALL_MEMBERS} from '@constants/post_draft';
import {MESSAGE_TYPE, SNACK_BAR_TYPE} from '@constants/snack_bar';
import {useServerUrl} from '@context/server';
import DatabaseManager from '@database/manager';
import DraftUploadManager from '@managers/draft_upload_manager';
import * as DraftUtils from '@utils/draft';
import {isReactionMatch} from '@utils/emoji/helpers';
import {getErrorMessage, getFullErrorMessage, getSafetyErrorMessage} from '@utils/errors';
import {scheduledPostFromPost} from '@utils/post';
import {canPostDraftInChannelOrThread} from '@utils/scheduled_post';
import {showSnackBar} from '@utils/snack_bar';
import {confirmOutOfOfficeDisabled} from '@utils/user';

import type CustomEmojiModel from '@typings/database/models/servers/custom_emoji';

export type CreateResponse = {
    data?: boolean;
    error?: unknown;
    response?: Post | ScheduledPost;
}

type Props = {
    value: string;
    channelId: string;
    rootId: string;
    maxMessageLength: number;
    files: FileInfo[];
    customEmojis: CustomEmojiModel[];
    enableConfirmNotificationsToChannel?: boolean;
    useChannelMentions: boolean;
    membersCount: number;
    userIsOutOfOffice: boolean;
    currentUserId: string;
    postPriority: PostPriority;
    isComposer?: boolean;
    isFromDraftView?: boolean;
    retryFromSchedule?: boolean;
    clearDraft: () => void;
    canPost?: boolean;
    channelIsArchived?: boolean;
    channelIsReadOnly?: boolean;
    deactivatedChannel?: boolean;
    onPostCreated?: (postId: string) => void;
    postBoRConfig?: PostBoRConfig;
}

export const useHandleSendMessage = ({
    value,
    channelId,
    rootId,
    files,
    maxMessageLength,
    customEmojis,
    enableConfirmNotificationsToChannel,
    useChannelMentions,
    membersCount = 0,
    userIsOutOfOffice,
    currentUserId,
    postPriority,
    isFromDraftView,
    retryFromSchedule = false,
    isComposer,
    canPost,
    channelIsArchived,
    channelIsReadOnly,
    deactivatedChannel,
    clearDraft,
    onPostCreated,
    postBoRConfig,
}: Props) => {
    const intl = useIntl();
    const serverUrl = useServerUrl();
    const [sendingMessage, setSendingMessage] = useState(false);
    const [channelTimezoneCount, setChannelTimezoneCount] = useState(0);

    const revision = useMemo(() => ({serverUrl, currentUserId, channelId, rootId, value, files, postPriority, postBoRConfig}), [serverUrl, currentUserId, channelId, rootId, value, files, postPriority, postBoRConfig]);
    const currentRevision = useRef<typeof revision | undefined>(revision);
    currentRevision.current = revision;
    useEffect(() => () => {
        currentRevision.current = undefined;
    }, []);

    const canSend = useMemo(() => {
        if (sendingMessage) {
            return false;
        }

        const messageLength = value.trim().length;

        if (messageLength > maxMessageLength) {
            return false;
        }

        if (files.length) {
            const loadingComplete = !files.some((file) => DraftUploadManager.isUploading(file.clientId!));
            return loadingComplete;
        }

        return messageLength > 0;
    }, [sendingMessage, value, files, maxMessageLength]);

    const handleReaction = useCallback((emoji: string, add: boolean) => {
        handleReactionToLatestPost(serverUrl, emoji, add, rootId);
        clearDraft();
        setSendingMessage(false);
    }, [serverUrl, rootId, clearDraft]);

    const beginSubmission = useCallback(() => (isComposer ? beginDraftSubmission(serverUrl, currentUserId, channelId, rootId, value, files, postPriority, postBoRConfig) : undefined),
        [isComposer, serverUrl, currentUserId, channelId, rootId, value, files, postPriority, postBoRConfig]);

    const doSubmitMessage = useCallback(async (schedulingInfo?: SchedulingInfo) => {
        const postFiles = files.filter((f) => !f.failed);
        const post = {
            user_id: currentUserId,
            channel_id: channelId,
            root_id: rootId,
            message: value,
        } as Post;

        if (!rootId && (
            postPriority.priority ||
            postPriority.requested_ack ||
            postPriority.persistent_notifications)
        ) {
            post.metadata = {
                priority: postPriority,
            };
        }

        if (postBoRConfig?.enabled) {
            post.type = 'burn_on_read';
        }

        const generation = getLoginGeneration(serverUrl);
        const database = DatabaseManager.serverDatabases[serverUrl]?.database;
        const submission = beginSubmission();
        if (isComposer && !submission) {
            setSendingMessage(false);
            return {data: false};
        }
        try {
            if (isFromDraftView && !schedulingInfo && !await canPostDraftInChannelOrThread({
                serverUrl, rootId, intl, canPost, channelIsArchived, channelIsReadOnly, deactivatedChannel,
            })) {
                return {data: false};
            }
            const result = schedulingInfo ? createScheduledPost(serverUrl, scheduledPostFromPost(post, schedulingInfo, postPriority, postFiles)) : createPost(serverUrl, post, postFiles, retryFromSchedule);
            const response: {error?: unknown; post?: Post; response?: Post | ScheduledPost} = await result;
            if (response.error) {
                const safety = getSafetyErrorMessage(response.error);
                const message = safety ? intl.formatMessage(safety) : getErrorMessage(response.error);
                if (!schedulingInfo) {
                    showSnackBar({barType: SNACK_BAR_TYPE.CREATE_POST_ERROR, customMessage: message, type: MESSAGE_TYPE.ERROR});
                }
                return {error: message};
            }
            if (!(schedulingInfo ? response.response?.id : response.post?.id)) {
                return {data: false};
            }
            await submission?.clear();

            // Saved-post confirmation is displayed after dismissing its original action sheet.
            const sameSavedPost = isFromDraftView && !currentRevision.current &&
                generation === getLoginGeneration(serverUrl) && database === DatabaseManager.serverDatabases[serverUrl]?.database;
            if (!submission && (currentRevision.current === revision || sameSavedPost)) {
                clearDraft();
            }
            if (currentRevision.current === revision) {
                if ('post' in response && response.post?.id) {
                    onPostCreated?.(response.post.root_id || response.post.id);
                }
                if (!isFromDraftView) {
                    DeviceEventEmitter.emit(Events.POST_LIST_SCROLL_TO_BOTTOM, rootId ? Screens.THREAD : Screens.CHANNEL);
                }
            }
            return {data: true};
        } finally {
            submission?.end();
            setSendingMessage(false);
        }
    }, [beginSubmission, isComposer, files, currentUserId, channelId, rootId, value, postPriority, postBoRConfig, isFromDraftView, retryFromSchedule, serverUrl, intl, canPost, channelIsArchived, channelIsReadOnly, deactivatedChannel, clearDraft, onPostCreated, revision]);

    const showSendToAllOrChannelOrHereAlert = useCallback((calculatedMembersCount: number, atHere: boolean, schedulingInfo?: SchedulingInfo) => {
        const notifyAllMessage = DraftUtils.buildChannelWideMentionMessage(intl, calculatedMembersCount, channelTimezoneCount, atHere);
        return DraftUtils.confirmSend(
            (accept, cancel) => DraftUtils.alertChannelWideMention(intl, notifyAllMessage, accept, cancel),
            () => doSubmitMessage(schedulingInfo),
            () => setSendingMessage(false),
        );
    }, [intl, channelTimezoneCount, doSubmitMessage]);

    const sendCommand = useCallback(async () => {
        const status = DraftUtils.getStatusFromSlashCommand(value);
        if (userIsOutOfOffice && status) {
            const updateStatus = (newStatus: string) => {
                setStatus(serverUrl, {
                    status: newStatus,
                    last_activity_at: Date.now(),
                    manual: true,
                    user_id: currentUserId,
                });
            };
            confirmOutOfOfficeDisabled(intl, status, updateStatus);
            setSendingMessage(false);
            return;
        }

        const submission = beginSubmission();
        if (isComposer && !submission) {
            setSendingMessage(false);
            return;
        }
        try {
            const {data, error} = await executeCommand(serverUrl, intl, value, channelId, rootId);
            if (error) {
                DraftUtils.alertSlashCommandFailed(intl, getFullErrorMessage(error));
                return;
            }
            if (submission) {
                await submission.clear();
            } else if (currentRevision.current === revision) {
                clearDraft();
            }

            if (currentRevision.current === revision && data?.goto_location && !value.startsWith('/leave')) {
                handleGotoLocation(serverUrl, intl, data.goto_location);
            }
        } finally {
            submission?.end();
            setSendingMessage(false);
        }
    }, [value, userIsOutOfOffice, serverUrl, intl, channelId, rootId, clearDraft, currentUserId, beginSubmission, isComposer, revision]);

    const sendMessage = useCallback(async (schedulingInfo?: SchedulingInfo) => {
        const notificationsToChannel = enableConfirmNotificationsToChannel && useChannelMentions;
        const toAllOrChannel = value ? DraftUtils.textContainsAtAllAtChannel(value) : false;
        const toHere = value ? DraftUtils.textContainsAtHere(value) : false;

        if (value.indexOf('/') === 0 && !schedulingInfo) {
            // Don't execute slash command when scheduling message
            return sendCommand();
        }
        if (notificationsToChannel && membersCount > NOTIFY_ALL_MEMBERS && (toAllOrChannel || toHere)) {
            return showSendToAllOrChannelOrHereAlert(membersCount, toHere && !toAllOrChannel, schedulingInfo);
        }
        return doSubmitMessage(schedulingInfo);
    }, [enableConfirmNotificationsToChannel, useChannelMentions, value, membersCount, sendCommand, showSendToAllOrChannelOrHereAlert, doSubmitMessage]);

    const handleSendMessage = useCallback(async (schedulingInfo?: SchedulingInfo) => {
        if (!canSend) {
            return Promise.resolve();
        }

        setSendingMessage(true);

        const match = isReactionMatch(value, customEmojis);
        if (match && !files.length) {
            handleReaction(match.emoji, match.add);
            return Promise.resolve();
        }

        const hasFailedAttachments = files.some((f) => f.failed);
        if (hasFailedAttachments) {
            return DraftUtils.confirmSend(
                (accept, cancel) => DraftUtils.alertAttachmentFail(intl, accept, cancel),
                () => sendMessage(schedulingInfo),
                () => setSendingMessage(false),
            );
        }
        return sendMessage(schedulingInfo);
    }, [canSend, value, customEmojis, files, handleReaction, intl, sendMessage]);

    useEffect(() => {
        getChannelTimezones(serverUrl, channelId).then(({channelTimezones}) => {
            setChannelTimezoneCount(channelTimezones?.length || 0);
        });
    }, [serverUrl, channelId]);

    return {
        handleSendMessage,
        canSend,
    };
};
