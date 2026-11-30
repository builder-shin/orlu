// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {useCallback, useContext} from 'react';

import {getLoginGeneration} from '@actions/local/session/transition';
import {GalleryPostContext, type GalleryPost, rememberGalleryOpening} from '@context/gallery_access';
import {useServerUrl} from '@context/server';
import DatabaseManager from '@database/manager';
import {useUserBlocks} from '@hooks/user_blocks';
import {openGalleryAtIndex} from '@utils/gallery';

import type {GalleryItemType} from '@typings/screens/gallery';

export function useOpenGallery(sourceForItem?: (item: GalleryItemType) => GalleryPost | undefined) {
    const serverUrl = useServerUrl();
    const blocks = useUserBlocks();
    const enclosing = useContext(GalleryPostContext);
    const database = DatabaseManager.serverDatabases[serverUrl]?.database;
    const generation = getLoginGeneration(serverUrl);
    return useCallback((...args: Parameters<typeof openGalleryAtIndex>) => {
        const items = args[2];
        const posts = items.map((item) => {
            const source = sourceForItem?.(item) || enclosing;
            if (item.postId && item.postId !== source?.postId) {
                return {postId: item.postId};
            }
            return source;
        });
        rememberGalleryOpening({serverUrl, database, generation, owner: blocks.owner, items, posts});
        openGalleryAtIndex(...args);
    }, [serverUrl, database, generation, blocks.owner, enclosing, sourceForItem]);
}
