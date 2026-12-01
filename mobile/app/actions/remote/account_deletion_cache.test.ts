// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {File} from 'expo-file-system';

import {withLoginTransition} from '@actions/local/session/transition';
import {ActionType} from '@constants';
import {MM_TABLES} from '@constants/database';
import DatabaseManager from '@database/manager';
import NetworkManager from '@managers/network_manager';
import TestHelper from '@test/test_helper';
import {getLocalFilePathFromFile} from '@utils/file';

import {reconcileDeletionCache} from './account_deletion_cache';

import type PostModel from '@typings/database/models/servers/post';

jest.mock('@managers/network_manager');

it('reconciles an absent account using authoritative post IDs and preserves peer replies, thread drafts and other profiles', async () => {
    const server = 'cache-deletion-test';
    await DatabaseManager.init([server]);
    const {database, operator} = DatabaseManager.getServerDatabaseAndOperator(server);
    const root = TestHelper.fakePost({id: 'root', user_id: 'gone', message: 'old content', update_at: 1});
    const file = {...TestHelper.fakeFileInfo(), id: 'retiredFile', post_id: 'removed'};
    const gone = TestHelper.fakePost({id: 'removed', user_id: 'gone', metadata: {files: [file]}});
    const peer = TestHelper.fakePost({id: 'reply', root_id: 'root', user_id: 'peer', message: 'keep reply'});
    try {
        await operator.handleSystem({systems: [{id: 'currentUserId', value: 'peer'}], prepareRecordsOnly: false});
        await operator.handleUsers({users: ['gone', 'peer', 'left'].map((id) => TestHelper.fakeUser({id})), prepareRecordsOnly: false});
        await operator.handlePosts({posts: [root, gone, peer], order: [], actionType: ActionType.POSTS.RECEIVED_NEW, skipPostsInChannel: true});
        await operator.handleDraft({drafts: [{channel_id: root.channel_id, root_id: root.id, message: 'keep draft', files: [], update_at: 1}], prepareRecordsOnly: false});
        const status = {status_code: 503};
        const client = {
            requestHeaders: {},
            getKnownUsers: jest.fn().mockResolvedValue([]),
            getProfilesByIds: jest.fn().mockResolvedValue([{id: 'left'}]),
            getPostsByIds: jest.fn().mockRejectedValueOnce(status).mockResolvedValueOnce([root, gone]).mockResolvedValueOnce([{...root, type: 'account_deleted_root', delete_at: 7, update_at: 8, message: '', user_id: ''}]).mockRejectedValue({status_code: 404, server_error_id: 'app.post.get.app_error'}),
        };
        jest.mocked(NetworkManager.getClient).mockReturnValue(client as never);
        const posts = database.get<PostModel>(MM_TABLES.SERVER.POST);
        await reconcileDeletionCache(server, 'gone');
        expect(await database.get(MM_TABLES.SERVER.USER).query().fetchIds()).not.toContain('gone');
        expect((await posts.find('root')).message).toBe('old content');
        await reconcileDeletionCache(server, 'gone');
        expect((await posts.find('root')).message).toBe('old content');
        await reconcileDeletionCache(server);
        const anchor = await posts.find('root');
        expect([anchor.type, anchor.deleteAt, anchor.userId, anchor.message]).toEqual(['account_deleted_root', 7, '', '']);
        await operator.handlePosts({posts: [{...root, update_at: 20}], order: [], actionType: ActionType.POSTS.RECEIVED_SINCE});
        expect((await posts.find('root')).message).toBe('');
        expect((await posts.find('reply')).message).toBe('keep reply');
        expect(await posts.query().fetchIds()).not.toContain('removed');
        await operator.handlePosts({posts: [gone], order: [], actionType: ActionType.POSTS.RECEIVED_SINCE});
        await operator.handleFiles({files: [file], prepareRecordsOnly: false});
        expect(await posts.query().fetchIds()).not.toContain('removed');
        expect(await database.get(MM_TABLES.SERVER.FILE).query().fetchIds()).not.toContain(file.id);
        const drafts = await anchor.drafts.fetch();
        expect(drafts.map((draft) => [draft.rootId, draft.message])).toEqual([['root', 'keep draft']]);
        expect((await database.get(MM_TABLES.SERVER.USER).query().fetchIds()).sort()).toEqual(['left', 'peer']);
    } finally {
        await DatabaseManager.deleteServerDatabase(server);
    }
});

it('hides a permission-filtered post without permanently erasing it and restores a fresh authorized response', async () => {
    const server = 'cache-visibility-test';
    await DatabaseManager.init([server]);
    const {database, operator} = DatabaseManager.getServerDatabaseAndOperator(server);
    const file = TestHelper.fakeFileInfo({id: 'visible-file', post_id: 'message'});
    const original = TestHelper.fakePost({id: 'message', user_id: 'restricted', message: 'legitimate content', root_id: 'thread', metadata: {files: [file]}});
    const args = {actionType: ActionType.POSTS.RECEIVED_SINCE, skipPostsInChannel: true, order: []};
    const response = () => ({...original, metadata: {files: [file]}});
    const client = {
        requestHeaders: {},
        getKnownUsers: jest.fn().mockResolvedValue([]),
        getProfilesByIds: jest.fn().mockResolvedValueOnce([]).mockResolvedValue([{id: 'restricted'}]),
        getPostsByIds: jest.fn().mockRejectedValueOnce({status_code: 404, server_error_id: 'proxy.route_missing'}).mockResolvedValueOnce([]).mockImplementation(async () => [response()]),
    };
    jest.mocked(NetworkManager.getClient).mockReturnValue(client as never);
    try {
        await operator.handleSystem({systems: [{id: 'currentUserId', value: 'reader'}], prepareRecordsOnly: false});
        await operator.handleUsers({users: [TestHelper.fakeUser({id: 'restricted'})], prepareRecordsOnly: false});
        await operator.handlePosts({...args, posts: [response()]});
        const posts = database.get<PostModel>(MM_TABLES.SERVER.POST);
        const files = database.get(MM_TABLES.SERVER.FILE);
        await reconcileDeletionCache(server);
        expect((await posts.find(original.id)).message).toBe('legitimate content');
        await reconcileDeletionCache(server);
        expect(await posts.query().fetchIds()).not.toContain(original.id);
        expect(await files.query().fetchIds()).not.toContain(file.id);
        await operator.handlePosts({...args, posts: [response()]});
        expect(await posts.query().fetchIds()).not.toContain(original.id);
        await reconcileDeletionCache(server, undefined, [original.id]);
        const restored = await posts.find(original.id);
        expect([restored.message, restored.rootId]).toEqual(['legitimate content', 'thread']);
        expect(await files.query().fetchIds()).toContain(file.id);
    } finally {
        await DatabaseManager.deleteServerDatabase(server);
    }
});

it('limits a deleted account event to that UID while another author regains access', async () => {
    const server = 'overlapping-authors';
    await DatabaseManager.init([server]);
    const {database, operator} = DatabaseManager.getServerDatabaseAndOperator(server);
    const peer = TestHelper.fakeUser({id: 'peer'});
    const file = TestHelper.fakeFileInfo({id: 'peer-file', post_id: 'peer-post'});
    const post = TestHelper.fakePost({id: 'peer-post', user_id: peer.id, message: 'peer content', metadata: {files: [file]}});
    const client = {
        requestHeaders: {},
        getProfilesByIds: jest.fn().mockResolvedValue([peer]),
        getPostsByIds: jest.fn().mockResolvedValue([post]),
    };
    jest.mocked(NetworkManager.getClient).mockReturnValue(client as never);
    try {
        await operator.handleSystem({systems: [{id: 'currentUserId', value: 'reader'}, {id: 'account-unavailable-post:' + post.id, value: true}, {id: 'deletion-review-author:peer', value: true}], prepareRecordsOnly: false});
        await operator.handleUsers({users: [peer, TestHelper.fakeUser({id: 'gone'})], prepareRecordsOnly: false});
        await reconcileDeletionCache(server, 'gone');
        expect(client.getProfilesByIds).toHaveBeenCalledWith([peer.id]);
        expect(await database.get(MM_TABLES.SERVER.USER).query().fetchIds()).toEqual([peer.id]);
        expect((await database.get<PostModel>(MM_TABLES.SERVER.POST).find(post.id)).message).toBe('peer content');
        expect(await database.get(MM_TABLES.SERVER.FILE).query().fetchIds()).toEqual([file.id]);
        expect(await database.get(MM_TABLES.SERVER.SYSTEM).query().fetchIds()).not.toContain('deletion-review-author:' + peer.id);
    } finally {
        await DatabaseManager.deleteServerDatabase(server);
    }
});

const nextTurn = () => new Promise<void>((resolve) => setImmediate(resolve));
function deferred<T>() {
    let resolve!: (value: T) => void;
    const promise = new Promise<T>((r) => {
        resolve = r;
    });
    return {promise, resolve};
}

it('applies a later denial after both the in-flight allow and its database commit, then permits a fresh recovery', async () => {
    const server = 'overlapping-lookups';
    await DatabaseManager.init([server]);
    const {database, operator} = DatabaseManager.getServerDatabaseAndOperator(server);
    const file = TestHelper.fakeFileInfo({id: 'attachment', post_id: 'race'});
    const visible = () => TestHelper.fakePost({id: 'race', user_id: 'peer', root_id: 'thread', message: 'current content', metadata: {files: [file]}});
    const entered = deferred<void>();
    const allow = deferred<Post[]>();
    const deny = Promise.resolve<Post[]>([]);
    let calls = 0;
    const client = {
        requestHeaders: {},
        getKnownUsers: jest.fn().mockResolvedValue(['peer']),
        getProfilesByIds: jest.fn().mockResolvedValue([{id: 'peer'}]),
        getPostsByIds: jest.fn((ids: string[]) => {
            if (ids[0] === 'independent') {
                return Promise.resolve([]);
            }
            calls++;
            if (calls === 1) {
                entered.resolve();
                return allow.promise;
            }
            return calls === 2 ? deny : Promise.resolve([visible()]);
        }),
    };
    jest.mocked(NetworkManager.getClient).mockReturnValue(client as never);
    const writerEntered = deferred<void>();
    const commit = deferred<void>();
    const write = operator.restoreVerifiedPosts.bind(operator);
    const writer = jest.spyOn(operator, 'restoreVerifiedPosts');
    try {
        await operator.handleSystem({systems: [{id: 'currentUserId', value: 'reader'}, {id: 'account-unavailable-post:race', value: true}, {id: 'account-unavailable-post:independent', value: true}], prepareRecordsOnly: false});
        writer.mockImplementation(async (...args) => {
            if (args[0].some((post) => post.id === 'race')) {
                writerEntered.resolve();
                await commit.promise;
            }
            await write(...args);
        });
        const older = reconcileDeletionCache(server, undefined, ['race']);
        await entered.promise;
        const newer = reconcileDeletionCache(server, undefined, ['race', 'independent']);
        await nextTurn();
        const whileRequestPending = calls;
        const independentStarted = client.getPostsByIds.mock.calls.some(([ids]) => ids.length === 1 && ids[0] === 'independent');
        allow.resolve([visible()]);
        await writerEntered.promise;
        await nextTurn();
        const whileCommitPending = calls;
        commit.resolve();
        await Promise.all([older, newer]);
        expect([whileRequestPending, whileCommitPending, calls]).toEqual([1, 1, 2]);
        expect(independentStarted).toBe(true);
        expect(await database.get(MM_TABLES.SERVER.POST).query().fetchIds()).toEqual([]);
        expect(await database.get(MM_TABLES.SERVER.FILE).query().fetchIds()).toEqual([]);
        expect(await database.get(MM_TABLES.SERVER.SYSTEM).query().fetchIds()).toContain('account-unavailable-post:race');
        await reconcileDeletionCache(server, undefined, ['race']);
        expect((await database.get<PostModel>(MM_TABLES.SERVER.POST).find('race')).rootId).toBe('thread');
        expect(await database.get(MM_TABLES.SERVER.FILE).query().fetchIds()).toEqual([file.id]);
    } finally {
        commit.resolve();
        writer.mockRestore();
        await DatabaseManager.deleteServerDatabase(server);
    }
});

it.each(['owner', 'database'])('skips a prepared recovery at commit after replacement of its %s', async (replacement) => {
    const server = 'recovery-commit-' + replacement;
    const other = server + '-other';
    await DatabaseManager.init([server, other]);
    const original = DatabaseManager.serverDatabases[server]!;
    const {database, operator} = original;
    const peer = TestHelper.fakePost({id: 'local-post', user_id: 'author', message: 'original'});
    const client = {requestHeaders: {}, getPostsByIds: jest.fn().mockResolvedValue([peer]), getKnownUsers: jest.fn().mockResolvedValue([]), getProfilesByIds: jest.fn().mockResolvedValue([])};
    jest.mocked(NetworkManager.getClient).mockReturnValue(client as never);
    try {
        await operator.handleSystem({systems: [{id: 'currentUserId', value: 'A'}, {id: 'account-unavailable-post:' + peer.id, value: true}], prepareRecordsOnly: false});
        const write = operator.restoreVerifiedPosts.bind(operator);
        jest.spyOn(operator, 'restoreVerifiedPosts').mockImplementationOnce(async (...args) => {
            if (replacement === 'owner') {
                await operator.handleSystem({systems: [{id: 'currentUserId', value: 'B'}], prepareRecordsOnly: false});
            } else {
                DatabaseManager.serverDatabases[server] = DatabaseManager.serverDatabases[other];
            }
            await write(...args);
        });
        await reconcileDeletionCache(server, undefined, [peer.id]);
        expect(await database.get(MM_TABLES.SERVER.POST).query().fetchIds()).toEqual([]);
        expect(await database.get(MM_TABLES.SERVER.SYSTEM).query().fetchIds()).toContain('account-unavailable-post:' + peer.id);
        expect(await DatabaseManager.serverDatabases[other]!.database.get(MM_TABLES.SERVER.POST).query().fetchIds()).toEqual([]);
    } finally {
        DatabaseManager.serverDatabases[server] = original;
        await DatabaseManager.deleteServerDatabase(server);
        await DatabaseManager.deleteServerDatabase(other);
    }
});

it('keeps the observed post and file unchanged when a login generation ends during recovery', async () => {
    const server = 'cancel-observed-recovery';
    await DatabaseManager.init([server]);
    const {database, operator} = DatabaseManager.getServerDatabaseAndOperator(server);
    const {POST, FILE, SYSTEM} = MM_TABLES.SERVER;
    const file = TestHelper.fakeFileInfo({id: 'existing-file', post_id: 'existing-post', name: 'previous'});
    const original = TestHelper.fakePost({id: 'existing-post', update_at: 1, message: 'previous', user_id: 'reader', file_ids: [file.id!]});
    const response = () => ({...original, update_at: 2, message: 'updated', metadata: {files: [{...file, name: 'updated'}]}});
    const client = {requestHeaders: {}, getKnownUsers: jest.fn().mockResolvedValue(['reader']), getPostsByIds: jest.fn().mockImplementation(async () => [response()])};
    jest.mocked(NetworkManager.getClient).mockReturnValue(client as never);
    try {
        await operator.handlePosts({posts: [original], order: [], actionType: ActionType.POSTS.RECEIVED_SINCE, skipPostsInChannel: true});
        await operator.handleFiles({files: [file], prepareRecordsOnly: false});
        const key = 'account-unavailable-post:' + original.id;
        await operator.handleSystem({systems: [{id: 'currentUserId', value: 'reader'}, {id: key, value: true}], prepareRecordsOnly: false});
        const cached = [await database.get(POST).find(original.id), await database.get(FILE).find(file.id!)];
        const before = cached.map((row) => ({...row._raw}));
        const handle = operator.handleFiles.bind(operator);
        const boundary = jest.spyOn(operator, 'handleFiles').mockImplementationOnce(async (...args) => {
            const rows = await handle(...args);
            await withLoginTransition(server, async () => undefined);
            return rows;
        });
        await reconcileDeletionCache(server, undefined, [original.id]);
        expect(boundary).toHaveBeenCalledTimes(1);
        expect(cached.map((row) => row._preparedState)).toEqual([null, null]);
        expect(cached.map((row) => row._raw)).toEqual(before);
        expect(await database.get(SYSTEM).query().fetchIds()).toContain(key);
        await reconcileDeletionCache(server, undefined, [original.id]);
        expect(cached[0]._raw).toMatchObject({message: 'updated'});
        expect(cached[1]._raw).toMatchObject({name: 'updated'});
        expect(await database.get(SYSTEM).query().fetchIds()).not.toContain(key);
    } finally {
        await DatabaseManager.deleteServerDatabase(server);
    }
});

it('lets a waiting recovery requery the same ID when its predecessor fails', async () => {
    const server = 'recovery-after-error';
    await DatabaseManager.init([server]);
    const {database, operator} = DatabaseManager.getServerDatabaseAndOperator(server);
    const post = TestHelper.fakePost({id: 'recovered', user_id: 'reader'});
    const entered = deferred<void>();
    const resume = deferred<void>();
    const lookup = jest.fn().mockImplementationOnce(async () => {
        entered.resolve();
        await resume.promise;
        throw new Error('disconnected');
    }).mockResolvedValue([post]);
    const client = {requestHeaders: {}, getPostsByIds: lookup, getKnownUsers: jest.fn().mockResolvedValue([])};
    jest.mocked(NetworkManager.getClient).mockReturnValue(client as never);
    try {
        await operator.handleSystem({systems: [{id: 'currentUserId', value: 'reader'}, {id: 'account-unavailable-post:' + post.id, value: true}], prepareRecordsOnly: false});
        const first = reconcileDeletionCache(server, undefined, [post.id]);
        await entered.promise;
        const next = reconcileDeletionCache(server, undefined, [post.id]);
        await nextTurn();
        const beforeRelease = lookup.mock.calls.length;
        resume.resolve();
        await Promise.all([first, next]);
        expect(beforeRelease).toBe(1);
        expect(lookup).toHaveBeenCalledTimes(2);
        expect(await database.get(MM_TABLES.SERVER.POST).query().fetchIds()).toEqual([post.id]);
    } finally {
        resume.resolve();
        await DatabaseManager.deleteServerDatabase(server);
    }
});

it('resumes pending downloads before the returned-post shortcut and protects another owner, database and reassigned file', async () => {
    const server = 'pending-downloads';
    const other = 'replacement-database';
    await DatabaseManager.init([server, other]);
    const original = DatabaseManager.serverDatabases[server]!;
    const replacement = DatabaseManager.serverDatabases[other]!;
    const {database, operator} = original;
    const {FILE, USER, SYSTEM} = MM_TABLES.SERVER;
    const old = TestHelper.fakePost({id: 'old', user_id: 'removed', update_at: 1});
    const anchor: Post = {...old, type: 'account_deleted_root', user_id: '', update_at: 2, delete_at: 2};
    const revoked = TestHelper.fakeFileInfo({id: 'revoked', post_id: old.id});
    const shared = TestHelper.fakeFileInfo({id: 'shared', post_id: old.id});
    const client = {requestHeaders: {}, getPostsByIds: jest.fn()};
    jest.mocked(NetworkManager.getClient).mockReturnValue(client as never);
    const users = (value: string) => [{id: 'currentUserId', value}];
    try {
        await operator.handleSystem({systems: users('A'), prepareRecordsOnly: false});
        await operator.handlePosts({posts: [old], order: [], actionType: ActionType.POSTS.RECEIVED_SINCE, skipPostsInChannel: true});
        await operator.handleFiles({files: [revoked, shared], prepareRecordsOnly: false});
        await operator.restoreVerifiedPosts([anchor], false, async () => Boolean((await database.get(FILE).query().fetchIds()).length));
        expect(await database.get(FILE).query().fetchIds()).toEqual([]);
        expect(await database.get(USER).query().fetchIds()).toEqual([]);
        jest.mocked(File).mockClear();
        await replacement.operator.handleSystem({systems: users('A'), prepareRecordsOnly: false});
        await replacement.operator.handleFiles({files: [revoked], prepareRecordsOnly: false});
        DatabaseManager.serverDatabases[server] = replacement;
        await reconcileDeletionCache(server, undefined, []);
        expect(await replacement.database.get(FILE).query().fetchIds()).toEqual([revoked.id]);
        DatabaseManager.serverDatabases[server] = original;
        await operator.handleSystem({systems: users('B'), prepareRecordsOnly: false});
        await reconcileDeletionCache(server, undefined, []);
        expect(File).not.toHaveBeenCalled();
        await operator.handleSystem({systems: users('A'), prepareRecordsOnly: false});
        await operator.handleFiles({files: [{...shared, post_id: 'independent'}], prepareRecordsOnly: false});
        await reconcileDeletionCache(server, undefined, []);
        await reconcileDeletionCache(server, undefined, []);
        expect(jest.mocked(File).mock.calls).toEqual([[getLocalFilePathFromFile(server, revoked)]]);
        expect(jest.mocked(File).mock.results[0].value.delete).toHaveBeenCalledTimes(1);
        expect(await database.get(FILE).query().fetchIds()).toEqual([shared.id]);
        expect(await database.get(SYSTEM).query().fetchIds()).toEqual(['currentUserId']);
        expect(client.getPostsByIds).not.toHaveBeenCalled();
    } finally {
        DatabaseManager.serverDatabases[server] = original;
        await DatabaseManager.deleteServerDatabase(server);
        await DatabaseManager.deleteServerDatabase(other);
    }
});
