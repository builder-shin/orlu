// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {type Database, Q} from '@nozbe/watermelondb';
import {createContext} from 'react';
import {combineLatest, map, switchMap} from 'rxjs';

import {MM_TABLES} from '@constants/database';
import {queryChannelsById} from '@queries/servers/channel';
import {queryPostsById} from '@queries/servers/post';
import {erasedPostKey, unavailablePostKey} from '@queries/servers/system';

import type {BlockSnapshot} from '@actions/remote/user_blocks';
import type {GalleryItemType} from '@typings/screens/gallery';

export type GalleryPost = {
    postId?: string;
    channelId?: string;
    authorId?: string;
    revealedFor?: BlockSnapshot;
};

export const GalleryPostContext = createContext<GalleryPost | undefined>(undefined);

type Opening = {
    serverUrl: string;
    database?: Database;
    owner: string;
    generation?: symbol;
    items: GalleryItemType[];
    posts: Array<GalleryPost | undefined>;
};

// The route carries only an identifier for this in-memory selection, including its per-post grants.
let serial = 0;
let pending: (Opening & {id: number}) | undefined;

export function rememberGalleryOpening(opening: Opening) {
    pending = {...opening, id: ++serial};
}

export function galleryOpeningId(items: GalleryItemType[]) {
    return pending?.items === items ? pending.id : undefined;
}

export function getGalleryOpening(id?: number) {
    return pending?.id === id ? pending : undefined;
}

export function releaseGalleryOpening(id?: number) {
    if (pending?.id === id) {
        pending = undefined;
    }
}

type Origin = {author?: string; channel?: string; deleted: boolean};

function observeDirectChannels(database: Database, origins: Origin[]) {
    const ids = [...new Set(origins.flatMap((origin) => (origin.channel ? [origin.channel] : [])))];
    return queryChannelsById(database, ids).observeWithColumns(['type']).pipe(map((channels) => {
        const direct = new Set(channels.filter((channel) => channel.type === 'D').map((channel) => channel.id));
        return origins.map((origin) => ({...origin, direct: Boolean(origin.channel && direct.has(origin.channel))}));
    }));
}

export function observeGalleryOrigins(database: Database, sources: Opening['posts']) {
    const ids = [...new Set(sources.flatMap((source) => (source?.postId ? [source.postId] : [])))];
    const seen = new Set<string>();
    const markers = database.get(MM_TABLES.SERVER.SYSTEM).query(Q.where('id', Q.oneOf(ids.flatMap((id) => [erasedPostKey(id), unavailablePostKey(id)]))));
    return combineLatest([queryPostsById(database, ids).observeWithColumns(['delete_at', 'user_id', 'channel_id']), markers.observe()]).pipe(
        switchMap(([posts, denied]) => {
            const rows = new Map(posts.map((post) => [post.id, post]));
            posts.forEach((post) => seen.add(post.id));
            const unavailable = new Set(denied.map((row) => row.id));
            const origins = sources.map((source) => {
                const id = source?.postId;
                const row = id && rows.get(id);
                const deleted = Boolean(id && (unavailable.has(erasedPostKey(id)) || unavailable.has(unavailablePostKey(id)) ||
                    (row ? row.deleteAt || row.type === 'account_deleted_root' : seen.has(id))));
                return {author: (row && row.userId) || source?.authorId, channel: (row && row.channelId) || source?.channelId, deleted};
            });
            return observeDirectChannels(database, origins);
        }),
    );
}
