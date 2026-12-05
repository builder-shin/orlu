// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import classNames from 'classnames';
import React, {useCallback, useMemo} from 'react';
import {FormattedMessage, useIntl} from 'react-intl';
import {useSelector} from 'react-redux';

import {CloseIcon} from '@orlu/compass-icons/components';

import {getCurrentChannelId} from '@orlu/redux/selectors/entities/channels';
import {getCurrentRelativeTeamUrl} from '@orlu/redux/selectors/entities/teams';
import {getCurrentUserId, makeGetDisplayName} from '@orlu/redux/selectors/entities/users';

import {getHistory} from 'utils/browser_history';
import type {QuoteReply as QuoteReplyType} from 'utils/quote_reply';

import type {GlobalState} from 'types/store';

import './quote_reply.scss';

type Props = {
    quote: QuoteReplyType;

    // Channel of the message showing the quote; the editor leaves it out (always the current channel).
    channelId?: string;

    // Shown in the editor: lets the user drop the reply target.
    onCancel?: () => void;
};

const QuoteReply = ({quote, channelId, onCancel}: Props) => {
    const {formatMessage} = useIntl();
    const getDisplayName = useMemo(() => makeGetDisplayName(), []);
    const isMe = useSelector((state: GlobalState) => getCurrentUserId(state) === quote.user_id);
    const name = useSelector((state: GlobalState) => getDisplayName(state, quote.user_id));
    const teamUrl = useSelector(getCurrentRelativeTeamUrl);
    const inCurrentChannel = useSelector((state: GlobalState) => !channelId || channelId === getCurrentChannelId(state));

    const jumpToQuoted = useCallback((e: React.MouseEvent) => {
        e.preventDefault();

        // The quoted message is always in the reply's channel. A /pl/ permalink swaps out the whole
        // channel view, so stay on the channel route and only focus the post.
        const channelPath = window.location.pathname.match(/^\/[^/]+\/(?:channels|messages)\/[^/]+/)?.[0];
        if (inCurrentChannel && channelPath) {
            getHistory().push(`${channelPath}/${quote.post_id}`);
            return;
        }
        getHistory().push(`${teamUrl}/pl/${quote.post_id}`);
    }, [inCurrentChannel, teamUrl, quote.post_id]);

    const title = isMe ? (
        <FormattedMessage
            id='quote_reply.to_me'
            defaultMessage='Reply to yourself'
        />
    ) : (
        <FormattedMessage
            id='quote_reply.to'
            defaultMessage='Reply to {name}'
            values={{name}}
        />
    );

    const snippet = quote.message || (quote.has_files ? formatMessage({id: 'quote_reply.attachment', defaultMessage: 'Attachment'}) : '');

    return (
        <div className={classNames('QuoteReply', {'QuoteReply--editor': Boolean(onCancel)})}>
            <button
                type='button'
                className='QuoteReply__body style--none'
                onClick={jumpToQuoted}
            >
                <span className='QuoteReply__title'>{title}</span>
                <span className='QuoteReply__message'>{snippet}</span>
            </button>
            {onCancel && (
                <button
                    type='button'
                    className='QuoteReply__cancel style--none'
                    aria-label={formatMessage({id: 'quote_reply.cancel', defaultMessage: 'Cancel reply'})}
                    onClick={onCancel}
                >
                    <CloseIcon size={18}/>
                </button>
            )}
        </div>
    );
};

export default QuoteReply;
