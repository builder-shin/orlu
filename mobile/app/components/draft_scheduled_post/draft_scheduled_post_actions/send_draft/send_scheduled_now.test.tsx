// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {act, fireEvent, waitFor} from '@testing-library/react-native';
import React from 'react';

import {retryFailedPost} from '@actions/remote/post';
import {ActionType} from '@constants';
import {MM_TABLES} from '@constants/database';
import {DRAFT_TYPE_SCHEDULED} from '@constants/draft';
import DatabaseManager from '@database/manager';
import NetworkManager from '@managers/network_manager';
import {queryScheduledPost} from '@queries/servers/scheduled_post';
import {renderWithEverything} from '@test/intl-test-helper';
import TestHelper from '@test/test_helper';
import * as PostUtils from '@utils/post';

import SendDraft from './send_draft';

import type FileModel from '@typings/database/models/servers/file';
import type PostModel from '@typings/database/models/servers/post';

jest.mock('@screens/navigation', () => ({dismissBottomSheet: jest.fn()}));
jest.mock('@utils/snack_bar');

it.each(['request', 'client setup'])('publishes once after a send-now failure during %s, one retry and the due time', async (failure) => {
    const serverUrl = 'scheduled-retry';
    const attachment = TestHelper.fakeFileInfo({id: 'attachment', post_id: 'schedule', localPath: ''});
    const scheduled = TestHelper.fakeScheduledPost({
        id: 'schedule',
        channel_id: 'room',
        user_id: 'writer',
        message: 'scheduled',
        scheduled_at: Date.now() + 60000,
        file_ids: [attachment.id!],
        metadata: {files: [attachment]},
    });
    const pending = new Map([[scheduled.id, scheduled]]);
    const published: string[] = [];
    const client = {
        getChannelTimezones: jest.fn().mockResolvedValue([]),
        createPost: jest.fn(async (post: Post) => {
            published.push(post.message);
            return {...post, id: 'posted', create_at: Date.now(), metadata: {files: [{...attachment, post_id: 'posted'}]}};
        }),
        deleteScheduledPost: jest.fn(async (id: string) => {
            const removed = pending.get(id);
            pending.delete(id);
            return removed;
        }),
    };
    const getClient = jest.spyOn(NetworkManager, 'getClient').mockReturnValue(client as unknown as ReturnType<typeof NetworkManager.getClient>);
    const confirm = jest.spyOn(PostUtils, 'sendMessageWithAlert').mockImplementation(jest.fn());
    await DatabaseManager.init([serverUrl]);
    try {
        const {database, operator} = DatabaseManager.getServerDatabaseAndOperator(serverUrl);
        await operator.handleSystem({systems: [{id: 'currentUserId', value: scheduled.user_id}], prepareRecordsOnly: false});
        await operator.handleScheduledPosts({actionType: ActionType.SCHEDULED_POSTS.CREATE_OR_UPDATED_SCHEDULED_POST, scheduledPosts: [scheduled], prepareRecordsOnly: false});
        await operator.handleFiles({files: [attachment], prepareRecordsOnly: false});
        const fileRows = database.get<FileModel>(MM_TABLES.SERVER.FILE);
        const schedules = queryScheduledPost(database, scheduled.channel_id);
        const posts = database.get<PostModel>(MM_TABLES.SERVER.POST).query();
        const sendNow = async (fail = false) => {
            const [source] = await schedules.fetch();
            const screen = renderWithEverything(
                <SendDraft
                    canPost={true}
                    channelId={scheduled.channel_id}
                    channelName='room'
                    channelType='O'
                    currentUserId={scheduled.user_id}
                    customEmojis={[]}
                    draftType={DRAFT_TYPE_SCHEDULED}
                    files={source.files}
                    maxMessageLength={1000}
                    persistentNotificationInterval={0}
                    persistentNotificationMaxRecipients={0}
                    postId={scheduled.id}
                    postPriority={{priority: ''}}
                    rootId=''
                    useChannelMentions={false}
                    userIsOutOfOffice={false}
                    value={source.message}
                />, {database, serverUrl});
            await act(async () => {
                fireEvent.press(screen.getByTestId('send_draft_button'));
            });
            if (fail && failure === 'client setup') {
                getClient.mockImplementationOnce(() => {
                    throw new Error('client unavailable');
                });
            } else if (fail) {
                client.createPost.mockRejectedValueOnce(new Error('temporarily unavailable'));
            }
            await act(async () => {
                await confirm.mock.lastCall![0].sendMessageHandler();
            });
            screen.unmount();
        };

        await sendNow(true);
        expect(await schedules.fetchIds()).toEqual([scheduled.id]);
        expect(client.deleteScheduledPost).not.toHaveBeenCalled();
        const [retained] = await schedules.fetch();
        expect(retained.message).toBe(scheduled.message);
        expect(retained.files.map((file) => file.id)).toEqual(scheduled.file_ids);
        const retainedFileOwner = (await fileRows.find(attachment.id!)).postId;
        const failed = (await posts.fetch()).filter((row) => row.props?.failed);

        // Follow the channel retry if exposed, otherwise retry from the retained schedule.
        if (failed.length) {
            await retryFailedPost(serverUrl, failed[0]);
        } else {
            await sendNow();
            await waitFor(async () => expect(await schedules.fetchCount()).toBe(0));
        }

        const afterDue = scheduled.scheduled_at + 1;
        for (const remaining of pending.values()) {
            if (remaining.scheduled_at <= afterDue) {
                published.push(remaining.message || '');
            }
        }

        expect({published, retainedFileOwner}).toEqual({published: [scheduled.message], retainedFileOwner: attachment.post_id});
        expect((await fileRows.find(attachment.id!)).postId).toBe('posted');
        expect(failed).toHaveLength(0);
        expect(await posts.fetchIds()).toEqual(['posted']);
        expect(client.createPost).toHaveBeenLastCalledWith(expect.objectContaining({file_ids: [attachment.id]}));
    } finally {
        await DatabaseManager.destroyServerDatabase(serverUrl);
        jest.restoreAllMocks();
    }
});
