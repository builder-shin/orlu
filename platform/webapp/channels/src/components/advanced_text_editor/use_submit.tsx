// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type React from 'react';
import {useCallback, useEffect, useMemo, useRef, useState} from 'react';
import {useDispatch, useSelector, useStore} from 'react-redux';

import type {ServerError} from '@orlu/types/errors';
import type {Post} from '@orlu/types/posts';
import type {SchedulingInfo} from '@orlu/types/schedule_post';

import {FileTypes} from '@orlu/redux/action_types';
import {getChannelTimezones} from '@orlu/redux/actions/channels';
import {Client4} from '@orlu/redux/client';
import {Permissions} from '@orlu/redux/constants';
import {getChannel, getAllChannelStats} from '@orlu/redux/selectors/entities/channels';
import {makeGetFileIdsForPost} from '@orlu/redux/selectors/entities/files';
import {getConfig} from '@orlu/redux/selectors/entities/general';
import {getPost} from '@orlu/redux/selectors/entities/posts';
import {haveIChannelPermission} from '@orlu/redux/selectors/entities/roles';
import {getCurrentUserId, getStatusForUserId} from '@orlu/redux/selectors/entities/users';

import {unsetEditingPost, type CreatePostOptions} from 'actions/post_actions';
import {scrollPostListToBottom} from 'actions/views/channel';
import type {OnSubmitOptions, SubmitPostReturnType} from 'actions/views/create_comment';
import {onSubmit} from 'actions/views/create_comment';
import {openModal} from 'actions/views/modals';
import {editPost} from 'actions/views/posts';
import {makeGetDraft} from 'selectors/drafts';

import EditChannelHeaderModal from 'components/edit_channel_header_modal';
import EditChannelPurposeModal from 'components/edit_channel_purpose_modal';
import NotifyConfirmModal from 'components/notify_confirm_modal';
import PostDeletedModal from 'components/post_deleted_modal';
import ResetStatusModal from 'components/reset_status_modal';

import Constants, {ModalIdentifiers, UserStatuses} from 'utils/constants';
import {isErrorInvalidSlashCommand, isServerError, specialMentionsInText} from 'utils/post_utils';

import type {GlobalState} from 'types/store';
import type {PostDraft} from 'types/store/draft';
import {isPostDraftEmpty} from 'types/store/draft';

import useGroups from './use_groups';

function getStatusFromSlashCommand(message: string) {
    const tokens = message.split(' ');
    const command = tokens[0] || '';
    if (command[0] !== '/') {
        return '';
    }
    const status = command.substring(1);
    if (status === 'online' || status === 'away' || status === 'dnd' || status === 'offline') {
        return status;
    }

    return '';
}

const useSubmit = (
    draft: PostDraft,
    postError: React.ReactNode,
    channelId: string,
    rootId: string,
    serverError: (ServerError & {submittedMessage?: string}) | null,
    lastBlurAt: React.MutableRefObject<number>,
    focusTextbox: (forceFocust?: boolean) => void,
    setServerError: (err: (ServerError & {submittedMessage?: string}) | null) => void,
    setShowPreview: (showPreview: boolean) => void,
    handleDraftChange: (draft: PostDraft, options?: {instant?: boolean; show?: boolean}) => void,
    prioritySubmitCheck: (onConfirm: () => void, onExited?: () => void) => boolean,
    afterOptimisticSubmit?: () => void,
    afterSubmit?: (response: SubmitPostReturnType) => void,
    skipCommands?: boolean,
    isInEditMode?: boolean,
    postId?: string,
    onConfirmed?: (draft: PostDraft) => (draftIsCurrent: boolean, locationIsCurrent: boolean, scheduled: boolean) => void,
) => {
    const getGroupMentions = useGroups(channelId, draft.message);

    const dispatch = useDispatch();
    const store = useStore<GlobalState>();
    const latestDraft = useRef(draft);
    latestDraft.current = draft;
    const mounted = useRef(false);
    useEffect(() => {
        mounted.current = true;
        return () => {
            mounted.current = false;
        };
    }, []);

    const getFilesIdsForPost = useMemo(() => makeGetFileIdsForPost(), []);
    const getDraft = useMemo(() => makeGetDraft(), []);
    const postFileIds = useSelector((state: GlobalState) => getFilesIdsForPost(state, postId || ''));

    const isDraftSubmitting = useRef(false);
    const [errorClass, setErrorClass] = useState<string | null>(null);
    const isDirectOrGroup = useSelector((state: GlobalState) => {
        const channel = getChannel(state, channelId);
        if (!channel) {
            return false;
        }
        return channel.type === Constants.DM_CHANNEL || channel.type === Constants.GM_CHANNEL;
    });

    const channel = useSelector((state: GlobalState) => {
        return getChannel(state, channelId);
    });

    const isRootDeleted = useSelector((state: GlobalState) => {
        if (!rootId) {
            return false;
        }
        const post = getPost(state, rootId);
        if (!post || post.delete_at || post.state === 'DELETED') {
            return true;
        }

        return false;
    });

    const enableConfirmNotificationsToChannel = useSelector((state: GlobalState) => getConfig(state).EnableConfirmNotificationsToChannel === 'true');
    const channelMembersCount = useSelector((state: GlobalState) => getAllChannelStats(state)[channelId]?.member_count ?? 1);
    const userIsOutOfOffice = useSelector((state: GlobalState) => {
        const currentUserId = getCurrentUserId(state);
        return getStatusForUserId(state, currentUserId) === UserStatuses.OUT_OF_OFFICE;
    });
    const useChannelMentions = useSelector((state: GlobalState) => {
        const channel = getChannel(state, channelId);
        if (!channel) {
            return false;
        }
        return haveIChannelPermission(state, channel.team_id, channel.id, Permissions.USE_CHANNEL_MENTIONS);
    });

    const editingPostRefocusId = useSelector((state: GlobalState) => state.views.posts.editingPost.refocusId);

    const showPostDeletedModal = useCallback(() => {
        dispatch(openModal({
            modalId: ModalIdentifiers.POST_DELETED_MODAL,
            dialogType: PostDeletedModal,
        }));
    }, [dispatch]);

    const handleFileChange = useCallback((submittingDraft: PostDraft) => {
        // sets the updated data for file IDs by post ID part
        dispatch({
            type: FileTypes.RECEIVED_FILES_FOR_POST,
            data: submittingDraft.fileInfos,
            postId,
        });

        // removes the data for the deleted files from store
        const deletedFileIds = postFileIds.filter((id: string) => !submittingDraft.fileInfos.find((file) => file.id === id));
        if (deletedFileIds) {
            dispatch({
                type: FileTypes.REMOVED_FILE,
                data: {
                    fileIds: deletedFileIds,
                },
            });
        }
    }, [dispatch, postFileIds, postId]);

    const doSubmit = useCallback(async (submittingDraft: PostDraft = draft, schedulingInfo?: SchedulingInfo, createPostOptions?: CreatePostOptions) => {
        if (submittingDraft.uploadsInProgress.length > 0) {
            isDraftSubmitting.current = false;
            return undefined;
        }

        if (postError && !createPostOptions?.ignorePostError) {
            setErrorClass('animation--highlight');
            setTimeout(() => {
                setErrorClass(null);
            }, Constants.ANIMATION_TIMEOUT);
            isDraftSubmitting.current = false;
            return undefined;
        }

        if (isPostDraftEmpty(draft)) {
            isDraftSubmitting.current = false;
            return undefined;
        }

        if (!schedulingInfo) {
            if (isRootDeleted) {
                showPostDeletedModal();
                isDraftSubmitting.current = false;
                return undefined;
            }
        }

        if (!schedulingInfo && serverError && !isErrorInvalidSlashCommand(serverError)) {
            isDraftSubmitting.current = false;
            return undefined;
        }

        const fasterThanHumanWillClick = 150;
        const forceFocus = Date.now() - lastBlurAt.current < fasterThanHumanWillClick;
        focusTextbox(forceFocus);

        setServerError(null);

        const state = store.getState();
        const submittedUser = getCurrentUserId(state);
        const submittedScope = state.entities.preferences?.userBlocks?.scope;
        const submittedUrl = Client4.getUrl();
        const submittedToken = Client4.getToken();
        const sameActor = () => {
            const current = store.getState();
            return getCurrentUserId(current) === submittedUser &&
                Client4.getUrl() === submittedUrl && Client4.getToken() === submittedToken &&
                (!submittedScope || current.entities.preferences?.userBlocks?.scope === submittedScope);
        };
        const sameSubmission = () => latestDraft.current === draft && sameActor();
        const stillCurrent = () => mounted.current && sameSubmission();
        const locationIsCurrent = () => mounted.current && latestDraft.current.channelId === channelId && latestDraft.current.rootId === rootId;
        const confirmed = onConfirmed?.(draft);

        const ignoreSlash = skipCommands || (isErrorInvalidSlashCommand(serverError) && serverError?.submittedMessage === submittingDraft.message);
        const options: OnSubmitOptions = {
            ignoreSlash,
            afterSubmit: afterSubmit || confirmed ? (response) => {
                if (!sameActor()) {
                    return;
                }
                if (response.created && !response.error) {
                    confirmed?.(stillCurrent(), locationIsCurrent(), Boolean(schedulingInfo));
                }
                if (sameSubmission()) {
                    afterSubmit?.(response);
                }
            } : undefined,
            afterOptimisticSubmit: afterOptimisticSubmit ? () => {
                if (stillCurrent()) {
                    afterOptimisticSubmit();
                }
            } : undefined,

            // The editor can compare the live draft, including changes not persisted yet.
            keepDraft: true,
        };

        const clearedDraft: PostDraft = {
            message: '',
            fileInfos: [],
            uploadsInProgress: [],
            createAt: 0,
            updateAt: 0,
            channelId,
            rootId,
        };

        // createPost waits for the server when safety checks are on, so clear the editor right away
        // and put the draft back if the post fails. Commands still wait, as their errors keep the text.
        const clearEarly = !isInEditMode && !schedulingInfo && !(submittingDraft.message.startsWith('/') && !ignoreSlash);
        const restoreDraft = () => {
            const live = locationIsCurrent() ? latestDraft.current : getDraft(store.getState(), channelId, rootId);
            const typedSince = live !== draft && live !== clearedDraft && !isPostDraftEmpty(live);
            handleDraftChange(typedSince ? {
                ...live,
                message: `${submittingDraft.message}\n${live.message}`,
                fileInfos: [...submittingDraft.fileInfos, ...live.fileInfos],
            } : submittingDraft, {instant: true});
        };

        try {
            let response;
            if (isInEditMode) {
                // The types of Post and PostDraft are mostly interchangeable, but our typing doesn't make it easy to
                // mix them without assertions like this
                response = await dispatch(editPost(submittingDraft as unknown as Post));
            } else {
                const publishing = dispatch(onSubmit(channelId, rootId, submittingDraft, options, schedulingInfo));
                if (clearEarly) {
                    handleDraftChange(clearedDraft, {instant: true});
                    if (!rootId) {
                        dispatch(scrollPostListToBottom());
                    }
                    isDraftSubmitting.current = false;
                }
                response = await publishing;
            }
            if (response?.error) {
                throw response.error;
            }

            if (clearEarly) {
                return {sent: true, current: stillCurrent()};
            }
            if (!stillCurrent()) {
                isDraftSubmitting.current = false;
                return {sent: true, current: false};
            }
            if (isInEditMode) {
                handleFileChange(submittingDraft);
            }
            setServerError(null);
            handleDraftChange(clearedDraft, {instant: true});
        } catch (err: unknown) {
            if (clearEarly) {
                if (!sameActor()) {
                    return undefined;
                }
                restoreDraft();
                if (!locationIsCurrent()) {
                    return undefined;
                }
            } else {
                isDraftSubmitting.current = false;
                if (!stillCurrent()) {
                    return undefined;
                }
            }
            if (isServerError(err)) {
                if (isErrorInvalidSlashCommand(err)) {
                    handleDraftChange(submittingDraft, {instant: true});
                }
                setServerError({
                    ...err,
                    submittedMessage: submittingDraft.message,
                });
            } else {
                setServerError(err as any);
            }
            return {error: isServerError(err) || err instanceof Error ? err.message : undefined};
        }

        if (!rootId && !schedulingInfo && !isInEditMode) {
            dispatch(scrollPostListToBottom());
        }

        if (isInEditMode) {
            // Refocus the main textbox before unsetting edit mode
            if (editingPostRefocusId) {
                const element = document.getElementById(editingPostRefocusId);
                element?.focus();
            }
            dispatch(unsetEditingPost());
        }

        isDraftSubmitting.current = false;
        return {sent: true, current: true};
    }, [
        dispatch,
        store,
        draft,
        postError,
        isRootDeleted,
        serverError,
        lastBlurAt,
        focusTextbox,
        setServerError,
        skipCommands,
        afterSubmit,
        afterOptimisticSubmit,
        onConfirmed,
        rootId,
        showPostDeletedModal,
        handleDraftChange,
        channelId,
        isInEditMode,
        handleFileChange,
        editingPostRefocusId,
        getDraft,
    ]);

    const setUpdatedFileIds = useCallback((draft: PostDraft) => {
        // new object creation is needed here to support sending a draft with files.
        // In case of draft, the PostDraft object is fetched from the redux store, which is immutable.
        // When user clicks 'Send Now' in drafts list, it will otherwise try to set a field on an immutable object.
        // Hence, creating a new object here.
        return {
            ...draft,
            file_ids: draft.fileInfos.map((fileInfo) => fileInfo.id),
        };
    }, []);

    const showNotifyAllModal = useCallback((mentions: string[], channelTimezoneCount: number, memberNotifyCount: number, onConfirm: () => void, onExited?: () => void) => {
        dispatch(openModal({
            modalId: ModalIdentifiers.NOTIFY_CONFIRM_MODAL,
            dialogType: NotifyConfirmModal,
            dialogProps: {
                mentions,
                channelTimezoneCount,
                memberNotifyCount,
                onConfirm,
                onExited,
            },
        }));
    }, [dispatch]);

    const handleSubmit = useCallback(async (submittingDraftParam = draft, schedulingInfo?: SchedulingInfo, options?: CreatePostOptions) => {
        if (!channel) {
            return undefined;
        }

        if (isDraftSubmitting.current) {
            return undefined;
        }

        const submittingDraft = setUpdatedFileIds(submittingDraftParam);
        setShowPreview(false);
        isDraftSubmitting.current = true;

        const notificationsToChannel = enableConfirmNotificationsToChannel && useChannelMentions;
        let memberNotifyCount = 0;
        let channelTimezoneCount = 0;
        let mentions: string[] = [];

        const specialMentions = specialMentionsInText(submittingDraft.message);
        const hasSpecialMentions = Object.values(specialMentions).includes(true);

        if (enableConfirmNotificationsToChannel && !hasSpecialMentions) {
            ({memberNotifyCount, channelTimezoneCount, mentions} = getGroupMentions(submittingDraft.message));
        }

        if (notificationsToChannel && channelMembersCount > Constants.NOTIFY_ALL_MEMBERS && hasSpecialMentions) {
            memberNotifyCount = channelMembersCount - 1;

            for (const k in specialMentions) {
                if (specialMentions[k]) {
                    mentions.push('@' + k);
                }
            }

            const {data} = await dispatch(getChannelTimezones(channelId));
            channelTimezoneCount = data ? data.length : 0;
        }

        let finishConfirmation: ((result: Awaited<ReturnType<typeof doSubmit>>) => void) | undefined;
        const confirmationResult = schedulingInfo ? new Promise<Awaited<ReturnType<typeof doSubmit>>>((resolve) => {
            finishConfirmation = resolve;
        }) : undefined;
        let confirmed = false;
        const onConfirm = () => {
            if (confirmed) {
                return;
            }
            confirmed = true;
            isDraftSubmitting.current = true;
            doSubmit(submittingDraft, schedulingInfo, options).then(finishConfirmation);
        };
        const onConfirmationExited = () => {
            if (!confirmed) {
                isDraftSubmitting.current = false;
                finishConfirmation?.(undefined);
            }
        };

        if (!isInEditMode && prioritySubmitCheck(onConfirm, onConfirmationExited)) {
            return confirmationResult;
        }

        if (!isInEditMode && memberNotifyCount > 0) {
            showNotifyAllModal(mentions, channelTimezoneCount, memberNotifyCount, onConfirm, onConfirmationExited);
            return confirmationResult;
        }

        if (!isInEditMode && !skipCommands && !schedulingInfo) {
            const status = getStatusFromSlashCommand(submittingDraft.message);
            if (userIsOutOfOffice && status) {
                const resetStatusModalData = {
                    modalId: ModalIdentifiers.RESET_STATUS,
                    dialogType: ResetStatusModal,
                    dialogProps: {newStatus: status},
                };

                dispatch(openModal(resetStatusModalData));

                handleDraftChange({
                    ...submittingDraft,
                    message: '',
                });
                isDraftSubmitting.current = false;
                return undefined;
            }

            if (submittingDraft.message.trimEnd() === '/header') {
                const editChannelHeaderModalData = {
                    modalId: ModalIdentifiers.EDIT_CHANNEL_HEADER,
                    dialogType: EditChannelHeaderModal,
                    dialogProps: {channel},
                };

                dispatch(openModal(editChannelHeaderModalData));

                handleDraftChange({
                    ...submittingDraft,
                    message: '',
                });
                isDraftSubmitting.current = false;
                return undefined;
            }

            if (!isDirectOrGroup && submittingDraft.message.trimEnd() === '/purpose') {
                const editChannelPurposeModalData = {
                    modalId: ModalIdentifiers.EDIT_CHANNEL_PURPOSE,
                    dialogType: EditChannelPurposeModal,
                    dialogProps: {channel},
                };

                dispatch(openModal(editChannelPurposeModalData));

                handleDraftChange({
                    ...submittingDraft,
                    message: '',
                });
                isDraftSubmitting.current = false;
                return undefined;
            }
        }

        return doSubmit(submittingDraft, schedulingInfo, options);
    }, [
        doSubmit,
        draft,
        isDirectOrGroup,
        isInEditMode,
        channel,
        channelId,
        channelMembersCount,
        dispatch,
        enableConfirmNotificationsToChannel,
        skipCommands,
        handleDraftChange,
        showNotifyAllModal,
        useChannelMentions,
        userIsOutOfOffice,
        getGroupMentions,
        setShowPreview,
        prioritySubmitCheck,
        setUpdatedFileIds,
    ]);

    return [handleSubmit, errorClass] as const;
};

export default useSubmit;
