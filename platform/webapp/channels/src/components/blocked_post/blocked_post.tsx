// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useEffect, useState} from 'react';
import {FormattedMessage} from 'react-intl';
import {useDispatch, useSelector} from 'react-redux';

import {Button} from '@orlu/compass-ui/components/button';
import type {GlobalState} from '@orlu/types/store';

import {refreshUserBlocks} from '@orlu/redux/actions/user_blocks';
import {General} from '@orlu/redux/constants';
import {getChannel} from '@orlu/redux/selectors/entities/channels';
import {getUserBlockSnapshotStatus, isUserBlocked, supportsUserBlocks} from '@orlu/redux/selectors/entities/user_blocks';
import {getCurrentUserId} from '@orlu/redux/selectors/entities/users';

import 'components/safety_reports/safety_reports.scss';

type PostIdentity = {id?: string; user_id?: string; channel_id?: string};

export default function useBlockedPost(post?: PostIdentity, knownChannelType?: string, skip = false) {
    const dispatch = useDispatch();
    const actor = useSelector(getCurrentUserId);
    const status = useSelector(getUserBlockSnapshotStatus);
    const supported = useSelector(supportsUserBlocks);
    const channelType = useSelector((state: GlobalState) => knownChannelType ?? (post?.channel_id ? getChannel(state, post.channel_id)?.type : undefined));
    const blocked = useSelector((state: GlobalState) => Boolean(post?.user_id && isUserBlocked(state, post.user_id)));
    const revealKey = `${actor}:${post?.id}:${post?.user_id}`;
    const [revealedKey, setRevealedKey] = useState('');

    useEffect(() => {
        setRevealedKey('');
    }, [post?.id, post?.user_id, actor, blocked]);

    const shared = Boolean(!skip && actor && post?.user_id && post.user_id !== actor && channelType !== General.DM_CHANNEL);
    const waiting = shared && supported && status !== 'ready';
    const concealed = waiting || (shared && blocked && revealedKey !== revealKey);

    let placeholder: React.ReactNode = null;
    if (concealed) {
        placeholder = (
            <div className='BlockedPost'>
                {waiting ? (
                    <>
                        <span role='status'>
                            <FormattedMessage
                                id='safety.block.checking'
                                defaultMessage='Checking blocked users…'
                            />
                        </span>
                        {status === 'error' && (
                            <Button
                                size='small'
                                emphasis='tertiary'
                                onClick={() => dispatch(refreshUserBlocks())}
                            >
                                <FormattedMessage
                                    id='safety.retry'
                                    defaultMessage='Try again'
                                />
                            </Button>
                        )}
                    </>
                ) : (
                    <>
                        <span>
                            <FormattedMessage
                                id='safety.block.hidden'
                                defaultMessage='Message from a blocked user'
                            />
                        </span>
                        <Button
                            size='small'
                            emphasis='tertiary'
                            onKeyDown={(event) => event.stopPropagation()}
                            onClick={(event) => {
                                event.stopPropagation();
                                setRevealedKey(revealKey);
                            }}
                        >
                            <FormattedMessage
                                id='safety.block.show'
                                defaultMessage='Show message'
                            />
                        </Button>
                    </>
                )}
            </div>
        );
    }
    return {concealed, blocked: shared && blocked, placeholder};
}
