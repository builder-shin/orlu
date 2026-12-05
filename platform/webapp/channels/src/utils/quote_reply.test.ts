// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {TestHelper} from 'utils/test_helper';

import {getQuoteReply, makeQuoteReply, QUOTE_REPLY_PROP} from './quote_reply';

describe('quote_reply', () => {
    test('round-trips a post snapshot through props', () => {
        const post = TestHelper.getPostMock({id: 'p1', user_id: 'u1', message: 'a'.repeat(500)});
        const quote = getQuoteReply({[QUOTE_REPLY_PROP]: makeQuoteReply(post)});

        expect(quote).toEqual({post_id: 'p1', user_id: 'u1', message: 'a'.repeat(200), has_files: false});
    });

    test('ignores malformed props from other clients', () => {
        expect(getQuoteReply(undefined)).toBeNull();
        expect(getQuoteReply({[QUOTE_REPLY_PROP]: 'p1'})).toBeNull();
        expect(getQuoteReply({[QUOTE_REPLY_PROP]: {post_id: 1, user_id: 'u1'}})).toBeNull();
        expect(getQuoteReply({[QUOTE_REPLY_PROP]: {post_id: 'p1', user_id: 'u1', message: {}}})?.message).toBe('');
    });
});
