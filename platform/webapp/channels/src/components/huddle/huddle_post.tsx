// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import {FormattedMessage} from 'react-intl';
import {useSelector} from 'react-redux';

import type {HuddleParticipant} from '@orlu/types/huddles';
import type {Post} from '@orlu/types/posts';

import {ensureNumber, ensureString} from '@orlu/redux/utils/post_utils';

import {getHuddleForChannel, getHuddleParticipants, getMyHuddle, isHuddlesEnabled} from 'selectors/huddles';

import type {GlobalState} from 'types/store';

import {HuddleParticipantAvatar} from './huddle_bar';
import {useHuddleController} from './huddle_controller';

import './huddle_bar.scss';

const EMPTY: HuddleParticipant[] = [];

export default function HuddlePost({post}: {post: Post}) {
    const {join} = useHuddleController();
    const huddleId = ensureString(post.props?.huddle_id);
    const endAt = ensureNumber(post.props?.end_at);
    const live = useSelector((state: GlobalState) => !endAt && getHuddleForChannel(state, post.channel_id)?.id === huddleId);
    const participants = useSelector((state: GlobalState) => (live ? getHuddleParticipants(state, huddleId) : EMPTY));
    const inHuddle = useSelector((state: GlobalState) => getMyHuddle(state)?.huddleId === huddleId);
    const enabled = useSelector(isHuddlesEnabled);

    if (endAt) {
        return (
            <span className='HuddlePost'>
                <i
                    aria-hidden='true'
                    className='icon icon-headphones'
                />
                <FormattedMessage
                    id='huddle.post.ended'
                    defaultMessage='Huddle ended · {count, plural, one {# person} other {# people}} · {minutes} min'
                    values={{count: ensureNumber(post.props?.participant_count), minutes: Math.max(1, Math.round((endAt - post.create_at) / 60000))}}
                />
            </span>
        );
    }

    return (
        <span className='HuddlePost'>
            <i
                aria-hidden='true'
                className='icon icon-headphones'
            />
            <FormattedMessage
                id='huddle.post.started'
                defaultMessage='Huddle started'
            />
            <span className='HuddleBar__participants'>
                {participants.map((p) => (
                    <HuddleParticipantAvatar
                        key={p.user_id}
                        participant={p}
                    />
                ))}
            </span>
            {enabled && live && !inHuddle && (
                <button
                    className='btn btn-primary btn-xs'
                    onClick={() => join(post.channel_id)}
                >
                    <FormattedMessage
                        id='huddle.join'
                        defaultMessage='Join'
                    />
                </button>
            )}
        </span>
    );
}
