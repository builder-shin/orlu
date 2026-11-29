// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {Post} from '@orlu/types/posts';

import {getPostsByIdsBatched} from '@orlu/redux/actions/posts';
import {getPost} from '@orlu/redux/selectors/entities/posts';

import {makeUseEntity} from './useEntity';

export const usePost = makeUseEntity<Post>({
    name: 'usePost',
    fetch: (postId: string) => getPostsByIdsBatched([postId]),
    selector: getPost,
});
