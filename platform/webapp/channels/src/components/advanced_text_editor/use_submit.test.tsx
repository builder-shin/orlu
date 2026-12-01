// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {DeepPartial} from '@orlu/types/utilities';

import {Permissions} from '@orlu/redux/constants';

import {onSubmit} from 'actions/views/create_comment';
import {openModal} from 'actions/views/modals';

import {act, renderHookWithContext} from 'tests/react_testing_utils';
import {ModalIdentifiers} from 'utils/constants';

import type {GlobalState} from 'types/store';
import type {PostDraft} from 'types/store/draft';

import useSubmit from './use_submit';

jest.mock('actions/views/modals', () => ({
    openModal: jest.fn(() => ({type: ''})),
}));

jest.mock('actions/views/create_comment', () => ({
    ...jest.requireActual('actions/views/create_comment'),
    onSubmit: jest.fn(() => () => Promise.resolve({data: true})),
}));

describe('useSubmit', () => {
    const mockDraft: PostDraft = {
        message: 'Test message',
        fileInfos: [],
        uploadsInProgress: [],
        createAt: 0,
        updateAt: 0,
        channelId: 'channel_id',
        rootId: 'root_id',
    };

    type UseSubmitParams = Parameters<typeof useSubmit>;

    const mockPostError: UseSubmitParams[1] = null;
    const mockServerError: UseSubmitParams[4] = null;
    const mockLastBlurAt: UseSubmitParams[5] = {current: 0};
    const mockFocusTextbox: UseSubmitParams[6] = jest.fn();
    const mockSetServerError: UseSubmitParams[7] = jest.fn();
    const mockSetShowPreview: UseSubmitParams[8] = jest.fn();
    const mockHandleDraftChange: UseSubmitParams[9] = jest.fn();
    const mockPrioritySubmitCheck: UseSubmitParams[10] = jest.fn(() => false);
    const mockAfterOptimisticSubmit: UseSubmitParams[11] = jest.fn();
    const mockAfterSubmit: UseSubmitParams[12] = jest.fn();

    function getBaseState(): DeepPartial<GlobalState> {
        return {
            entities: {
                general: {
                    config: {
                        EnableConfirmNotificationsToChannel: 'true',
                    },
                },
                channels: {
                    channels: {
                        channel_id: {},
                    },
                    stats: {
                        channel_id: {
                            member_count: 1,
                        },
                    },
                },
                users: {
                    currentUserId: 'current_user_id',
                    profiles: {
                        current_user_id: {
                            id: 'current_user_id',
                            roles: 'system_admin',
                        },
                    },
                },
                roles: {
                    roles: {
                        system_admin: {
                            permissions: [Permissions.USE_CHANNEL_MENTIONS],
                        },
                    },
                },
            },
        };
    }

    function renderPendingSubmit(handleDraftChange: UseSubmitParams[9], setServerError: UseSubmitParams[7] = mockSetServerError) {
        let complete!: (result: {data?: {created: boolean}; error?: unknown}) => void;
        jest.mocked(onSubmit).mockReturnValueOnce(() => new Promise((resolve) => {
            complete = resolve;
        }));
        const visible = {draft: {...mockDraft, rootId: ''}};
        const hook = renderHookWithContext(() => useSubmit(
            visible.draft,
            null,
            visible.draft.channelId,
            visible.draft.rootId,
            null,
            mockLastBlurAt,
            mockFocusTextbox,
            setServerError,
            mockSetShowPreview,
            handleDraftChange,
            mockPrioritySubmitCheck,
        ), getBaseState());

        let submitted!: ReturnType<(typeof hook.result.current)[0]>;
        act(() => {
            submitted = hook.result.current[0]();
        });
        return {visible, hook, submitted, complete: (result: Parameters<typeof complete>[0]) => complete(result)};
    }

    const emptyEditor = expect.objectContaining({message: '', fileInfos: [], channelId: 'channel_id', rootId: ''});
    const rejection = {server_error_id: 'app.safety_filter.blocked', message: 'Blocked', status_code: 403};

    it('clears the editor before the server confirms the post', () => {
        const handleDraftChange = jest.fn();
        renderPendingSubmit(handleDraftChange);

        expect(handleDraftChange).toHaveBeenCalledTimes(1);
        expect(handleDraftChange).toHaveBeenCalledWith(emptyEditor, {instant: true});
    });

    it('does not clear composer changes entered while an earlier publication is pending', async () => {
        const handleDraftChange = jest.fn();
        const {visible, hook, submitted, complete} = renderPendingSubmit(handleDraftChange);
        visible.draft = {...visible.draft, message: 'Next draft'};
        hook.rerender();

        await act(async () => {
            complete({data: {created: true}});
            expect(await submitted).toEqual({sent: true, current: false});
        });
        expect(handleDraftChange).toHaveBeenCalledTimes(1);
        expect(handleDraftChange).toHaveBeenCalledWith(emptyEditor, {instant: true});
    });

    it('puts the draft back and shows the error when the server rejects the post', async () => {
        const handleDraftChange = jest.fn();
        const setServerError = jest.fn();
        const {submitted, complete} = renderPendingSubmit(handleDraftChange, setServerError);

        await act(async () => {
            complete({error: rejection});
            expect(await submitted).toEqual({error: 'Blocked'});
        });
        expect(handleDraftChange).toHaveBeenLastCalledWith(expect.objectContaining({message: 'Test message', channelId: 'channel_id', rootId: ''}), {instant: true});
        expect(setServerError).toHaveBeenLastCalledWith(expect.objectContaining({message: 'Blocked', submittedMessage: 'Test message'}));
    });

    it('keeps text typed after sending when the earlier post is rejected', async () => {
        const handleDraftChange = jest.fn();
        const {visible, hook, submitted, complete} = renderPendingSubmit(handleDraftChange);
        visible.draft = {...visible.draft, message: 'Next draft'};
        hook.rerender();

        await act(async () => {
            complete({error: rejection});
            await submitted;
        });
        expect(handleDraftChange).toHaveBeenLastCalledWith(expect.objectContaining({message: 'Test message\nNext draft'}), {instant: true});
    });

    it('waits for priority confirmation and returns the actual scheduling failure', async () => {
        const reason = {server_error_id: 'app.safety_filter.blocked', message: 'Scheduling rejected'};
        let confirm = () => {};
        let exit = () => {};
        const askPriority = (onConfirm: () => void, onExited?: () => void) => {
            confirm = onConfirm;
            exit = onExited ?? (() => {});
            return true;
        };
        jest.mocked(onSubmit).mockReturnValueOnce(() => Promise.resolve({error: reason}));
        const draft = {...mockDraft, rootId: ''};
        const {result} = renderHookWithContext(() => useSubmit(
            draft, null, draft.channelId, draft.rootId, null, mockLastBlurAt, mockFocusTextbox,
            mockSetServerError, mockSetShowPreview, mockHandleDraftChange, askPriority,
        ), getBaseState());
        let outcome: ReturnType<(typeof result.current)[0]>;
        act(() => {
            outcome = result.current[0](undefined, {scheduled_at: 12345, repeat_type: 'weekly', repeat_timezone: 'UTC'});
        });

        await act(async () => {
            confirm();
            exit();
            expect(await outcome).toEqual({error: reason.message});
        });
    });

    it('should check priority on non-edit mode', async () => {
        const {result} = renderHookWithContext(() => useSubmit(
            mockDraft,
            mockPostError,
            'channel_id',
            'root_id',
            mockServerError,
            mockLastBlurAt,
            mockFocusTextbox,
            mockSetServerError,
            mockSetShowPreview,
            mockHandleDraftChange,
            mockPrioritySubmitCheck,
            mockAfterOptimisticSubmit,
            mockAfterSubmit,
            false,
            false,
            'post_id',
        ), getBaseState());
        expect(result.current[0]).toBeDefined();

        const [handleSubmit] = result.current;

        await handleSubmit();

        expect(mockPrioritySubmitCheck).toHaveBeenCalled();
    });

    it('should not check priority on edit mode', async () => {
        const {result} = renderHookWithContext(() => useSubmit(
            mockDraft,
            mockPostError,
            'channel_id',
            'root_id',
            mockServerError,
            mockLastBlurAt,
            mockFocusTextbox,
            mockSetServerError,
            mockSetShowPreview,
            mockHandleDraftChange,
            mockPrioritySubmitCheck,
            mockAfterOptimisticSubmit,
            mockAfterSubmit,
            false,
            true,
            'post_id',
        ), getBaseState());
        expect(result.current[0]).toBeDefined();

        const [handleSubmit] = result.current;

        await handleSubmit();

        expect(mockPrioritySubmitCheck).not.toHaveBeenCalled();
    });

    it('should show notify all modal if member notify count is greater than 0 and not in edit mode', async () => {
        const baseState = getBaseState();
        baseState.entities!.channels!.stats!.channel_id!.member_count = 10;

        const draft = {...mockDraft, message: '@all'};
        const {result} = renderHookWithContext(() => useSubmit(
            draft,
            mockPostError,
            'channel_id',
            'root_id',
            mockServerError,
            mockLastBlurAt,
            mockFocusTextbox,
            mockSetServerError,
            mockSetShowPreview,
            mockHandleDraftChange,
            mockPrioritySubmitCheck,
            mockAfterOptimisticSubmit,
            mockAfterSubmit,
            false,
            false,
            'post_id',
        ), baseState);
        expect(result.current[0]).toBeDefined();

        const [handleSubmit] = result.current;

        await handleSubmit();

        expect(openModal).toHaveBeenCalledWith(expect.objectContaining({
            modalId: ModalIdentifiers.NOTIFY_CONFIRM_MODAL,
        }));
    });

    it('should show notify all modal if member notify count is greater than 0 in edit mode', async () => {
        const baseState = getBaseState();
        baseState.entities!.channels!.stats!.channel_id!.member_count = 10;
        const draft = {...mockDraft, message: '@all'};
        const {result} = renderHookWithContext(() => useSubmit(
            draft,
            mockPostError,
            'channel_id',
            'root_id',
            mockServerError,
            mockLastBlurAt,
            mockFocusTextbox,
            mockSetServerError,
            mockSetShowPreview,
            mockHandleDraftChange,
            mockPrioritySubmitCheck,
            mockAfterOptimisticSubmit,
            mockAfterSubmit,
            false,
            true,
            'post_id',
        ), baseState);
        expect(result.current[0]).toBeDefined();

        const [handleSubmit] = result.current;

        await handleSubmit();

        expect(openModal).not.toHaveBeenCalledWith(expect.objectContaining({
            modalId: ModalIdentifiers.NOTIFY_CONFIRM_MODAL,
        }));
    });

    it('should handle commands if not in edit mode', async () => {
        const draft = {...mockDraft, message: '/header'};
        const {result} = renderHookWithContext(() => useSubmit(
            draft,
            mockPostError,
            'channel_id',
            'root_id',
            mockServerError,
            mockLastBlurAt,
            mockFocusTextbox,
            mockSetServerError,
            mockSetShowPreview,
            mockHandleDraftChange,
            mockPrioritySubmitCheck,
            mockAfterOptimisticSubmit,
            mockAfterSubmit,
            false,
            false,
            'post_id',
        ), getBaseState());
        expect(result.current[0]).toBeDefined();

        const [handleSubmit] = result.current;

        await handleSubmit();

        expect(openModal).toHaveBeenCalledWith(expect.objectContaining({
            modalId: ModalIdentifiers.EDIT_CHANNEL_HEADER,
        }));
    });

    it('should not handle commands if in edit mode', async () => {
        const draft = {...mockDraft, message: '/header'};
        const {result} = renderHookWithContext(() => useSubmit(
            draft,
            mockPostError,
            'channel_id',
            'root_id',
            mockServerError,
            mockLastBlurAt,
            mockFocusTextbox,
            mockSetServerError,
            mockSetShowPreview,
            mockHandleDraftChange,
            mockPrioritySubmitCheck,
            mockAfterOptimisticSubmit,
            mockAfterSubmit,
            false,
            true,
            'post_id',
        ), getBaseState());
        expect(result.current[0]).toBeDefined();

        const [handleSubmit] = result.current;

        await handleSubmit();

        expect(openModal).not.toHaveBeenCalledWith(expect.objectContaining({
            modalId: ModalIdentifiers.EDIT_CHANNEL_HEADER,
        }));
    });
});

