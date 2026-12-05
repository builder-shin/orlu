// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {Post} from '@orlu/types/posts';

import {Posts} from '@orlu/redux/constants';
import {isPostEphemeral} from '@orlu/redux/utils/post_utils';

import {isSystemMessage} from 'utils/post_utils';

// A quote reply keeps a snapshot of the quoted message in the post props,
// so the quote still shows when the original is not loaded or later edited.
export const QUOTE_REPLY_PROP = 'orlu_reply_to';
export const QUOTE_REPLY_EVENT = 'orlu_quote_reply';

const SNIPPET_LENGTH = 200;

export type QuoteReply = {
    post_id: string;
    user_id: string;
    message: string;
    has_files?: boolean;
};

export function makeQuoteReply(post: Post): QuoteReply {
    return {
        post_id: post.id,
        user_id: post.user_id,
        message: (post.message || '').slice(0, SNIPPET_LENGTH),
        has_files: Boolean(post.file_ids?.length || post.metadata?.files?.length),
    };
}

// Props come from other users' clients, so check the shape before rendering.
export function getQuoteReply(props?: Record<string, unknown> | null): QuoteReply | null {
    const value = props?.[QUOTE_REPLY_PROP] as Partial<QuoteReply> | undefined;
    if (!value || typeof value !== 'object' || typeof value.post_id !== 'string' || typeof value.user_id !== 'string') {
        return null;
    }
    return {
        post_id: value.post_id,
        user_id: value.user_id,
        message: typeof value.message === 'string' ? value.message.slice(0, SNIPPET_LENGTH) : '',
        has_files: value.has_files === true,
    };
}

type QuoteReplyCheck = {
    post: Post;
    isReadOnly?: boolean;
    channelIsArchived?: boolean;
    shouldDisplayBurnOnReadConcealed?: boolean;
};

export function canQuoteReply({post, isReadOnly, channelIsArchived, shouldDisplayBurnOnReadConcealed}: QuoteReplyCheck) {
    return !isReadOnly && !channelIsArchived && !shouldDisplayBurnOnReadConcealed &&
        !isPostEphemeral(post) && !post.failed && !isSystemMessage(post) && post.state !== Posts.POST_DELETED;
}

export function requestQuoteReply(post: Post) {
    document.dispatchEvent(new CustomEvent<Post>(QUOTE_REPLY_EVENT, {detail: post}));
}
