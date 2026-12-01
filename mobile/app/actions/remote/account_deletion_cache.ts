// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {Q, type Database} from '@nozbe/watermelondb';
import {chunk} from 'lodash';

import {getLoginGeneration, isLoginInProgress} from '@actions/local/session/transition';
import {HEADER_AUTH} from '@client/rest/constants';
import {MM_TABLES} from '@constants/database';
import {PostTypes} from '@constants/post';
import DatabaseManager from '@database/manager';
import NetworkManager from '@managers/network_manager';
import {queryChannelMembers} from '@queries/servers/channel';
import {getCurrentUserId, queryUnavailablePosts, unavailablePostPrefix} from '@queries/servers/system';
import {isErrorWithStatusCode, isServerError} from '@utils/errors';
import {logDebug} from '@utils/log';

import type ChannelModel from '@typings/database/models/servers/channel';
import type PostModel from '@typings/database/models/servers/post';
import type SystemModel from '@typings/database/models/servers/system';
import type UserModel from '@typings/database/models/servers/user';

type PostLookup = (ids: string[]) => Promise<Post[]>;

// Overlapping IDs wait through the prior database commit. Unrelated IDs still share network pages.
const refreshing = new WeakMap<Database, Map<string, Promise<void>>>();
async function refreshInOrder(database: Database, ids: string[], refresh: PostLookup) {
    const pending = refreshing.get(database) ?? new Map<string, Promise<void>>();
    refreshing.set(database, pending);
    const groups = new Map<Promise<void> | undefined, string[]>();
    for (const id of new Set(ids)) {
        const prior = pending.get(id);
        const group = groups.get(prior) ?? [];
        group.push(id);
        groups.set(prior, group);
    }
    const work = Array.from(groups, async ([prior, page]) => {
        const result = Promise.resolve(prior).then(() => refresh(page));
        const settled = result.then(() => undefined, () => undefined);
        for (const id of page) {
            pending.set(id, settled);
        }
        try {
            return await result;
        } finally {
            for (const id of page) {
                if (pending.get(id) === settled) {
                    pending.delete(id);
                }
            }
        }
    });
    return (await Promise.all(work)).flat();
}

// This endpoint looks up SQL rows before viewer permissions. Its typed 404 proves all requested
// IDs are absent. A 200 may omit existing rows for access or retention reasons.
async function lookupPostIds(getPosts: PostLookup, ids: string[]) {
    try {
        return await getPosts(ids);
    } catch (error) {
        if (isErrorWithStatusCode(error) && error.status_code === 404 && isServerError(error) && error.server_error_id === 'app.post.get.app_error') {
            return null;
        }
        throw error;
    }
}

async function classifyPostIds(getPosts: PostLookup, ids: string[]) {
    const found = await lookupPostIds(getPosts, ids);
    const erased: string[] = [];
    const hidden: string[] = [];
    if (!found) {
        return {visible: [], erased: ids, hidden};
    }
    const visible = [...found];
    const returned = new Set(found.map((p) => p.id));
    for (const id of ids) {
        if (!returned.has(id)) {
            // A single-ID 200 was already filtered. A mixed result needs the ID-specific evidence.
            // eslint-disable-next-line no-await-in-loop
            const one = ids.length === 1 ? [] : await lookupPostIds(getPosts, [id]);
            if (one === null) {
                erased.push(id);
            } else if (one.length) {
                visible.push(...one);
            } else {
                hidden.push(id);
            }
        }
    }
    return {visible, erased, hidden};
}

// Bound concurrent server traffic and apply each verified page before requesting the next.
/* eslint-disable no-await-in-loop */
export async function reconcileDeletionCache(serverUrl: string, deletedUserId?: string, returnedPostIds?: string[], replyScope?: {rootId: string} | {channelId: string}) {
    try {
        const {database, operator} = DatabaseManager.getServerDatabaseAndOperator(serverUrl);
        const client = NetworkManager.getClient(serverUrl);
        const authorization = client.requestHeaders[HEADER_AUTH];
        const {CHANNEL, POST, USER} = MM_TABLES.SERVER;
        const generation = getLoginGeneration(serverUrl);
        const sameSession = () => !isLoginInProgress(serverUrl) && getLoginGeneration(serverUrl) === generation &&
            DatabaseManager.serverDatabases[serverUrl]?.database === database && NetworkManager.getClient(serverUrl) === client && client.requestHeaders[HEADER_AUTH] === authorization;

        // The preceding writer can remove its marker while this caller is reading it.
        const active = refreshing.get(database);
        const requested = returnedPostIds ?? Array.from(active?.keys() ?? []);
        const recheck = new Set(requested.filter((id) => active?.has(id)));
        const hiddenKeys = await queryUnavailablePosts(database, returnedPostIds).fetchIds();
        for (const key of hiddenKeys) {
            recheck.add(key.slice(unavailablePostPrefix.length));
        }
        const owner = await getCurrentUserId(database);
        if (!owner || !sameSession()) {
            return;
        }
        const canCommit = async () => sameSession() && await getCurrentUserId(database) === owner && sameSession();

        await operator.retryFileEvictions(owner, canCommit, sameSession);

        const refreshPosts = (postIds: string[], restore: boolean) => refreshInOrder(database, postIds, async (ids) => {
            if (!await canCommit()) {
                return [];
            }
            const {visible, erased, hidden} = await classifyPostIds((page) => client.getPostsByIds(page), ids);
            if (!sameSession()) {
                return [];
            }
            const changes = restore ? visible : visible.filter((p) => p.type === PostTypes.ACCOUNT_DELETED_ROOT);
            if (changes.length || erased.length || hidden.length) {
                await operator.restoreVerifiedPosts(changes, restore, canCommit, sameSession, {erased, hidden});
            }
            return await canCommit() ? visible : [];
        });
        if (replyScope) {
            // Incremental thread/channel pages cannot report physically removed replies. Only
            // verify cached, server-backed replies outside the response, including out-of-page ones.
            const scope = 'rootId' in replyScope ? Q.where('root_id', replyScope.rootId) : Q.where('channel_id', replyScope.channelId);
            const cached = await database.get<PostModel>(POST).query(scope, Q.where('root_id', Q.notEq('')), Q.where('delete_at', 0),
                Q.where('id', Q.notEq(Q.column('pending_post_id'))),
                Q.where('type', Q.notIn([PostTypes.EPHEMERAL, PostTypes.EPHEMERAL_ADD_TO_CHANNEL]))).fetchIds();
            const returned = new Set(returnedPostIds);
            for (const page of chunk(cached.filter((id) => !returned.has(id) && !recheck.has(id)), 100)) {
                await refreshPosts(page, false);
            }
        }
        const restoredAuthors = new Set<string>();
        for (const page of chunk([...recheck], 100)) {
            const restored = await refreshPosts(page, true);
            for (const post of restored) {
                if (post.user_id) {
                    restoredAuthors.add(post.user_id);
                }
            }
        }

        if (returnedPostIds && !restoredAuthors.size) {
            return;
        }

        // The set of shared-channel peers is a candidate list only. A team exit preserves the user's posts.
        const prefix = 'deletion-review-author:';
        const reviewRows = await database.get(MM_TABLES.SERVER.SYSTEM).query(Q.where('id', Q.like(prefix + '%'))).fetch();
        const pending = new Set(reviewRows.map((row) => row.id.slice(prefix.length)));
        const known = deletedUserId ? undefined : new Set(await client.getKnownUsers());
        const users = await database.get<UserModel>(USER).query(...(deletedUserId ? [Q.where('id', deletedUserId)] : [])).fetch();
        const candidates = new Set(users.filter((u) => u.id !== owner && !known?.has(u.id)).map((u) => u.id));
        for (const id of [...restoredAuthors, ...(deletedUserId ? [deletedUserId] : pending)]) {
            if (id !== owner) {
                candidates.add(id);
            }
        }
        const reviewGroups = chunk([...candidates].filter((id) => id !== deletedUserId), 100);
        if (deletedUserId && candidates.has(deletedUserId)) {
            reviewGroups.unshift([deletedUserId]);
        }
        for (const group of reviewGroups) {
            const unknown = group.filter((id) => id !== deletedUserId && (!pending.has(id) || restoredAuthors.has(id)));
            const profiles = unknown.length ? await client.getProfilesByIds(unknown) : [];
            const visibleProfiles = new Set(profiles.filter((profile) => unknown.includes(profile.id) && (!pending.has(profile.id) || !profile.delete_at)).map((profile) => profile.id));
            const recovered = [...visibleProfiles].filter((id) => pending.has(id) && restoredAuthors.has(id));
            if (recovered.length) {
                await database.write(async () => {
                    const keys = recovered.map((id) => prefix + id);
                    const rows = await database.get(MM_TABLES.SERVER.SYSTEM).query(Q.where('id', Q.oneOf(keys))).fetch();
                    if (await canCommit()) {
                        await database.batch(rows.map((row) => row.prepareDestroyPermanently()));
                    }
                });
            }
            const missing = group.filter((id) => !visibleProfiles.has(id));
            if (!missing.length || !sameSession()) {
                continue;
            }

            // Persist only the ID before the first post lookup. Network failures must not keep the profile.
            const reviewKeys = missing.map((id) => prefix + id);
            const markers = database.get<SystemModel>(MM_TABLES.SERVER.SYSTEM);
            await database.write(async () => {
                if (!sameSession()) {
                    return;
                }
                const [existing, profilesToRemove] = await Promise.all([
                    markers.query(Q.where('id', Q.oneOf(reviewKeys))).fetchIds(),
                    database.get<UserModel>(USER).query(Q.where('id', Q.oneOf(missing))).fetch(),
                ]);
                const additions = [];
                for (const key of reviewKeys) {
                    if (!existing.includes(key)) {
                        additions.push(markers.prepareCreate((row) => {
                            row._raw.id = key;
                            row.value = true;
                        }));
                    }
                }
                if (!await canCommit()) {
                    return;
                }
                await database.batch([...additions, ...profilesToRemove.map((row) => row.prepareDestroyPermanently())]);
            });
            const posts = await database.get<PostModel>(POST).query(Q.where('user_id', Q.oneOf(missing))).fetch();
            const remaining = new Set<string>();
            for (const page of chunk(posts.filter((p) => p.pendingPostId !== p.id), 100)) {
                const confirmed = await refreshPosts(page.map((p) => p.id), false);
                if (!sameSession()) {
                    return;
                }
                for (const p of confirmed) {
                    if (p.user_id && p.type !== PostTypes.ACCOUNT_DELETED_ROOT && !p.delete_at) {
                        remaining.add(p.user_id);
                    }
                }
            }
            if (sameSession()) {
                const finishedKeys = missing.filter((id) => !remaining.has(id)).map((id) => prefix + id);
                if (finishedKeys.length) {
                    await database.write(async () => {
                        const finished = await markers.query(Q.where('id', Q.oneOf(finishedKeys))).fetch();
                        if (!await canCommit()) {
                            return;
                        }
                        await database.batch(finished.map((row) => row.prepareDestroyPermanently()));
                    });
                }
            }
        }

        // Group and direct conversations have a bounded membership. Reconcile only the IDs already cached.
        const locked = await database.get<ChannelModel>(CHANNEL).query(Q.where('account_deletion_read_only', true)).fetch();
        for (const ch of locked) {
            const cached = await queryChannelMembers(database, ch.id).fetch();
            if (cached.length) {
                const onServer = await client.getChannelMembersByIds(ch.id, cached.map((m) => m.userId));
                const ids = new Set(onServer.map((m) => m.user_id));
                const gone = cached.filter((m) => !ids.has(m.userId));
                if (gone.length && sameSession()) {
                    await database.write(async () => {
                        if (await canCommit()) {
                            await database.batch(gone.map((m) => m.prepareDestroyPermanently()));
                        }
                    });
                }
            }
        }
    } catch {
        // Preserve local state when a lookup fails. The next connection retries from those same cached rows.
        logDebug('reconcileDeletionCache: refresh deferred');
    }
}
/* eslint-enable no-await-in-loop */
