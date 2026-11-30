// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import type {Post} from '@orlu/types/posts';

import {usePostAriaLabel} from 'utils/post_utils';

export type Props = React.HTMLProps<HTMLDivElement> & {
    post: Post;
    concealed?: boolean;
    autotranslated: boolean;
};

const PostAriaLabelDiv = React.forwardRef((props: Props, ref: React.Ref<HTMLDivElement>) => {
    const {
        children,
        post,
        concealed,
        autotranslated,
        ...otherProps
    } = props;

    const ariaLabel = usePostAriaLabel(concealed ? undefined : post, autotranslated);

    return (
        <div
            ref={ref}
            aria-label={concealed ? undefined : ariaLabel}
            {...otherProps}
        >
            {children}
        </div>
    );
});

PostAriaLabelDiv.displayName = 'PostAriaLabelDiv';

export default PostAriaLabelDiv;
