// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {act, renderHook} from '@testing-library/react-native';
import React from 'react';
import {IntlProvider} from 'react-intl';

import {updateDraftMessage} from '@actions/local/draft';
import {noteComposerEdit} from '@actions/local/submitted_draft';
import {getChannelTimezones} from '@actions/remote/channel';
import {executeCommand} from '@actions/remote/command';
import {createPost} from '@actions/remote/post';
import {createScheduledPost} from '@actions/remote/scheduled_post';
import {useServerUrl} from '@context/server';
import DatabaseManager from '@database/manager';
import {getDraft} from '@queries/servers/drafts';
import {showSnackBar} from '@utils/snack_bar';

import {useHandleSendMessage} from './handle_send_message';

jest.mock('@actions/remote/command');
jest.mock('@actions/remote/channel');
jest.mock('@actions/remote/post');
jest.mock('@actions/remote/scheduled_post');
jest.mock('@utils/snack_bar');
jest.mock('@context/server');

const server = 'command-draft-test';
const message = '/away';
const wrapper = ({children}: {children: React.ReactNode}) => <IntlProvider locale='en'>{children}</IntlProvider>;

const defaultProps: Parameters<typeof useHandleSendMessage>[0] = {
    channelId: 'a',
    rootId: '',
    value: 'message',
    files: [],
    customEmojis: [],
    maxMessageLength: 100,
    useChannelMentions: false,
    userIsOutOfOffice: false,
    currentUserId: 'actor',
    postPriority: {priority: ''},
    membersCount: 1,
    clearDraft: jest.fn(),
};

beforeEach(() => {
    jest.clearAllMocks();
    jest.mocked(useServerUrl).mockReturnValue(server);
    jest.mocked(getChannelTimezones).mockResolvedValue({channelTimezones: []});
});

it.each([undefined, '/away', 'new input'])('clears only the submitted command after returning to its channel (%s)', async (edit) => {
    await DatabaseManager.init([server]);
    const {database, operator} = DatabaseManager.getServerDatabaseAndOperator(server);
    try {
        await operator.handleSystem({systems: [{id: 'currentUserId', value: 'actor'}], prepareRecordsOnly: false});
        await updateDraftMessage(server, 'a', '', message);
        let finish!: () => void;
        jest.mocked(executeCommand).mockReturnValue(new Promise((resolve) => {
            finish = () => resolve({data: {} as CommandResponse});
        }));
        const hook = renderHook(({channelId, value}) => useHandleSendMessage({...defaultProps, channelId, value, isComposer: true}),
            {wrapper, initialProps: {channelId: 'a', value: message}});
        let sending: ReturnType<typeof hook.result.current.handleSendMessage>;
        await act(async () => {
            sending = hook.result.current.handleSendMessage();
        });
        hook.rerender({channelId: 'b', value: ''});
        hook.rerender({channelId: 'a', value: message});
        if (edit !== undefined) {
            noteComposerEdit(server, 'a', '');
            await updateDraftMessage(server, 'a', '', edit);
            hook.rerender({channelId: 'a', value: edit});
        }
        await act(async () => {
            finish();
            await sending;
        });
        expect((await getDraft(database, 'a', ''))?.message).toBe(edit);
    } finally {
        await DatabaseManager.destroyServerDatabase(server);
    }
});

it('requires a returned server post ID before clearing the draft', async () => {
    jest.mocked(createPost).mockResolvedValueOnce({data: true});
    const {result} = renderHook(() => useHandleSendMessage(defaultProps), {wrapper});
    await act(async () => {
        await result.current.handleSendMessage();
    });
    expect(defaultProps.clearDraft).not.toHaveBeenCalled();
});

it('leaves rejected schedule feedback to its owning picker', async () => {
    jest.mocked(createScheduledPost).mockResolvedValueOnce({error: 'app.safety_filter.blocked'});
    const {result} = renderHook(() => useHandleSendMessage(defaultProps), {wrapper});
    await act(async () => {
        await expect(result.current.handleSendMessage({scheduled_at: 1000})).resolves.toEqual({error: expect.any(String)});
    });
    expect(showSnackBar).not.toHaveBeenCalled();
    expect(defaultProps.clearDraft).not.toHaveBeenCalled();
});

it('preserves new input after a late slash command response', async () => {
    let finish!: () => void;
    jest.mocked(executeCommand).mockReturnValueOnce(new Promise((resolve) => {
        finish = () => resolve({data: {} as CommandResponse});
    }));
    const {result, rerender} = renderHook((value: string) => useHandleSendMessage({...defaultProps, value}), {initialProps: '/away', wrapper});
    let submit: ReturnType<typeof result.current.handleSendMessage>;
    await act(async () => {
        submit = result.current.handleSendMessage();
    });
    rerender('new message');
    await act(async () => {
        finish();
        await submit;
    });
    expect(defaultProps.clearDraft).not.toHaveBeenCalled();
});
