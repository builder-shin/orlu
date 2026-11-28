// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {ActionType} from '@constants';
import DatabaseManager from '@database/manager';
import {getThreadById, prepareThreadsFromReceivedPosts, queryThreads, queryThreadsInTeam} from '@queries/servers/thread';
import TestHelper from '@test/test_helper';

import type ServerDataOperator from '@database/operator/server_data_operator';
import type {Database} from '@nozbe/watermelondb';

const serverUrl = 'baseHandler.test.com';
const teamId = 'team-id-1';
const channelId = 'channel-id-1';

describe('prepareThreadsFromReceivedPosts', () => {
    let database: Database;
    let operator: ServerDataOperator;

    beforeEach(async () => {
        await DatabaseManager.init([serverUrl]);
        ({database, operator} = DatabaseManager.getServerDatabaseAndOperator(serverUrl));
    });

    afterEach(async () => {
        await DatabaseManager.destroyServerDatabase(serverUrl);
    });

    it('should preserve is_following when the post payload omits the field', async () => {
        const rootPost = TestHelper.fakePost({
            channel_id: channelId,
            id: 'root-post-id',
            create_at: 1,
            reply_count: 1,
        });

        await operator.handleThreads({
            threads: [{
                id: rootPost.id,
                reply_count: 1,
                last_reply_at: 1,
                last_viewed_at: 0,
                participants: [],
                is_following: true,
                unread_replies: 0,
                unread_mentions: 0,
                delete_at: 0,
                lastFetchedAt: 0,
                post: rootPost,
            } as ThreadWithLastFetchedAt],
            prepareRecordsOnly: false,
            teamId,
        });

        const postWithoutFollowFlag = {
            ...rootPost,
            reply_count: 2,
            last_reply_at: 2,
        };
        delete (postWithoutFollowFlag as {is_following?: boolean}).is_following;

        const models = await prepareThreadsFromReceivedPosts(operator, [postWithoutFollowFlag], true);
        expect(models).toHaveLength(1);
        await operator.batchRecords(models, 'prepareThreadsFromReceivedPosts');

        const thread = await getThreadById(database, rootPost.id);
        expect(thread).toBeDefined();
        expect(thread?.isFollowing).toBe(true);
        expect(thread?.replyCount).toBe(2);
    });

    it('should apply an explicit is_following false from the post payload', async () => {
        const rootPost = TestHelper.fakePost({
            channel_id: channelId,
            id: 'root-post-id-2',
            create_at: 1,
            reply_count: 1,
            is_following: true,
        });

        await operator.handleThreads({
            threads: [{
                id: rootPost.id,
                reply_count: 1,
                last_reply_at: 1,
                last_viewed_at: 0,
                participants: [],
                is_following: true,
                unread_replies: 0,
                unread_mentions: 0,
                delete_at: 0,
                lastFetchedAt: 0,
                post: rootPost,
            } as ThreadWithLastFetchedAt],
            prepareRecordsOnly: false,
            teamId,
        });

        const models = await prepareThreadsFromReceivedPosts(operator, [{
            ...rootPost,
            reply_count: 2,
            is_following: false,
        }], true);
        expect(models).toHaveLength(1);
        await operator.batchRecords(models, 'prepareThreadsFromReceivedPosts');

        const thread = await getThreadById(database, rootPost.id);
        expect(thread).toBeDefined();
        expect(thread?.isFollowing).toBe(false);
    });
});

describe('queryThreads with team DMs', () => {
    let database: Database;
    let operator: ServerDataOperator;

    beforeEach(async () => {
        await DatabaseManager.init([serverUrl]);
        ({database, operator} = DatabaseManager.getServerDatabaseAndOperator(serverUrl));

        const channels = [
            TestHelper.fakeChannel({id: 'open1', team_id: 'team1', type: 'O'}),
            TestHelper.fakeChannel({id: 'dm_team1', team_id: 'team1', type: 'D'}),
            TestHelper.fakeChannel({id: 'dm_team2', team_id: 'team2', type: 'D'}),
            TestHelper.fakeChannel({id: 'dm_bot', team_id: '', type: 'D'}),
        ];
        await operator.handleChannel({channels, prepareRecordsOnly: false});
        const posts = channels.map((c) => TestHelper.fakePost({id: `root_${c.id}`, channel_id: c.id, create_at: 1, reply_count: 1}));
        await operator.handlePosts({actionType: ActionType.POSTS.RECEIVED_NEW, order: posts.map((p) => p.id), posts, prepareRecordsOnly: false});
        await operator.handleThreads({
            threads: channels.map((c, i) => ({
                id: `root_${c.id}`,
                reply_count: 1,
                last_reply_at: 1,
                last_viewed_at: 0,
                participants: [],
                is_following: true,
                unread_replies: 0,
                unread_mentions: 0,
                delete_at: 0,
                lastFetchedAt: 0,
                post: posts[i],
            } as ThreadWithLastFetchedAt)),
            prepareRecordsOnly: false,
        });
    });

    afterEach(async () => {
        await DatabaseManager.destroyServerDatabase(serverUrl);
    });

    const ids = async (opts: Parameters<typeof queryThreads>[1]) => (await queryThreads(database, opts).fetch()).map((t) => t.id).sort();

    it('includes only the team DMs and teamless DMs when DMs are included', async () => {
        expect(await ids({teamId: 'team1', includeDmGm: true})).toEqual(['root_dm_bot', 'root_dm_team1', 'root_open1']);
    });

    it('excludes DMs when they are not included', async () => {
        expect(await ids({teamId: 'team1'})).toEqual(['root_dm_team1', 'root_open1']);
        expect(await ids({})).toEqual(['root_open1']);
    });
});

describe('queryThreadsInTeam with team DMs', () => {
    let database: Database;
    let operator: ServerDataOperator;

    beforeEach(async () => {
        await DatabaseManager.init([serverUrl]);
        ({database, operator} = DatabaseManager.getServerDatabaseAndOperator(serverUrl));

        const channels = [
            TestHelper.fakeChannel({id: 'open2', team_id: 'team2', type: 'O'}),
            TestHelper.fakeChannel({id: 'dm_team1', team_id: 'team1', type: 'D'}),
            TestHelper.fakeChannel({id: 'dm_team2', team_id: 'team2', type: 'D'}),
            TestHelper.fakeChannel({id: 'dm_bot', team_id: '', type: 'D'}),
        ];
        await operator.handleChannel({channels, prepareRecordsOnly: false});
        const posts = channels.map((c) => TestHelper.fakePost({id: `root_${c.id}`, channel_id: c.id, create_at: 1, reply_count: 1}));
        await operator.handlePosts({actionType: ActionType.POSTS.RECEIVED_NEW, order: posts.map((p) => p.id), posts, prepareRecordsOnly: false});
        const threads = channels.map((c, i) => ({
            id: `root_${c.id}`,
            reply_count: 1,
            last_reply_at: 1,
            last_viewed_at: 0,
            participants: [],
            is_following: true,
            unread_replies: 1,
            unread_mentions: 0,
            delete_at: 0,
            lastFetchedAt: 0,
            post: posts[i],
        } as ThreadWithLastFetchedAt));
        await operator.handleThreads({threads, prepareRecordsOnly: false});

        // Rows stored before the upgrade: every DM thread lives under every team.
        await operator.handleThreadInTeam({threadsMap: {team2: threads}, prepareRecordsOnly: false});
    });

    afterEach(async () => {
        await DatabaseManager.destroyServerDatabase(serverUrl);
    });

    it('hides DM threads of another team stored under this team', async () => {
        const result = await queryThreadsInTeam(database, 'team2', {hasReplies: true, isFollowing: true}).fetch();
        expect(result.map((t) => t.id).sort()).toEqual(['root_dm_bot', 'root_dm_team2', 'root_open2']);
    });
});
