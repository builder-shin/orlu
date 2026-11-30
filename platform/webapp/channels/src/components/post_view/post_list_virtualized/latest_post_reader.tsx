// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useMemo, type JSX} from 'react';
import {useSelector} from 'react-redux';

import type {Post} from '@orlu/types/posts';

import {getPost} from '@orlu/redux/selectors/entities/posts';

import useBlockedPost from 'components/blocked_post/blocked_post';

import {getLatestPostId, usePostAriaLabel} from 'utils/post_utils';

import type {GlobalState} from 'types/store';

interface Props {
    postIds?: string[];
    autotranslated: boolean;
}

const LatestPostReader = (props: Props): JSX.Element => {
    const {postIds, autotranslated} = props;
    const latestPostId = useMemo(() => getLatestPostId(postIds || []), [postIds]);
    const latestPost = useSelector<GlobalState, Post>((state) => getPost(state, latestPostId));

    const protection = useBlockedPost(latestPost);
    const ariaLabel = usePostAriaLabel(protection.concealed ? undefined : latestPost, autotranslated);

    return (
        <span
            className='sr-only'
            aria-live='polite'
        >
            {ariaLabel}
        </span>
    );
};

export default LatestPostReader;
