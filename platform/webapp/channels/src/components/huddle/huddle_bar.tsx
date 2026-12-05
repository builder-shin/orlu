// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import classNames from 'classnames';
import React from 'react';
import {FormattedMessage, useIntl} from 'react-intl';
import {useDispatch, useSelector} from 'react-redux';

import {WithTooltip} from '@orlu/shared/components/tooltip';
import type {HuddleParticipant} from '@orlu/types/huddles';

import {getChannel} from '@orlu/redux/selectors/entities/channels';
import {getUser} from '@orlu/redux/selectors/entities/users';

import {selectPostById} from 'actions/views/rhs';
import {getHuddleForChannel, getHuddleParticipants, getMyHuddle, isHuddlesEnabled} from 'selectors/huddles';

import Avatar from 'components/widgets/users/avatar';

import {imageURLForUser} from 'utils/utils';

import type {GlobalState} from 'types/store';

import {useHuddleController} from './huddle_controller';

import './huddle_bar.scss';

const EMPTY: HuddleParticipant[] = [];

export function HuddleParticipantAvatar({participant, speaking}: {participant: HuddleParticipant; speaking?: boolean}) {
    const {formatMessage} = useIntl();
    const user = useSelector((state: GlobalState) => getUser(state, participant.user_id));
    return (
        <span
            data-testid={`huddleParticipant-${participant.user_id}`}
            className={classNames('HuddleBar__participant', {'HuddleBar__participant--speaking': speaking})}
            title={user?.username}
        >
            <Avatar
                size='sm'
                url={imageURLForUser(participant.user_id, user?.last_picture_update)}
                username={user?.username}
            />
            {participant.muted && (
                <i
                    role='img'
                    className='icon icon-microphone-off HuddleBar__mutedIcon'
                    aria-label={formatMessage({id: 'huddle.muted', defaultMessage: 'Muted'})}
                />
            )}
        </span>
    );
}

export default function HuddleBar() {
    const {formatMessage} = useIntl();
    const dispatch = useDispatch();
    const {join, leave, toggleMute, muted, speaking, failed, detached} = useHuddleController();
    const mine = useSelector(getMyHuddle);
    const channel = useSelector((state: GlobalState) => (mine ? getChannel(state, mine.channelId) : undefined));
    const huddle = useSelector((state: GlobalState) => (mine ? getHuddleForChannel(state, mine.channelId) : undefined));
    const participants = useSelector((state: GlobalState) => (mine ? getHuddleParticipants(state, mine.huddleId) : EMPTY));
    const enabled = useSelector(isHuddlesEnabled);

    if (!mine || !enabled) {
        return null;
    }

    const muteLabel = muted ? formatMessage({id: 'huddle.unmute', defaultMessage: 'Unmute'}) : formatMessage({id: 'huddle.mute', defaultMessage: 'Mute'});
    const threadLabel = formatMessage({id: 'huddle.open_thread', defaultMessage: 'Open thread'});
    const leaveLabel = formatMessage({id: 'huddle.leave', defaultMessage: 'Leave huddle'});

    return (
        <div
            className='HuddleBar'
            role='region'
            aria-label={formatMessage({id: 'huddle.bar', defaultMessage: 'Huddle'})}
        >
            <div className='HuddleBar__title'>
                <i
                    aria-hidden='true'
                    className='icon icon-headphones'
                />
                <span className='HuddleBar__channel'>{channel?.display_name}</span>
            </div>
            <div className='HuddleBar__participants'>
                {participants.map((p) => (
                    <HuddleParticipantAvatar
                        key={p.user_id}
                        participant={p}
                        speaking={speaking[p.user_id]}
                    />
                ))}
            </div>
            {(failed || detached) && (
                <button
                    className='btn btn-xs btn-tertiary HuddleBar__rejoin'
                    onClick={() => join(mine.channelId)}
                >
                    {failed ? (
                        <FormattedMessage
                            id='huddle.rejoin'
                            defaultMessage='Disconnected. Rejoin'
                        />
                    ) : (
                        <FormattedMessage
                            id='huddle.join_here'
                            defaultMessage='Join in this tab'
                        />
                    )}
                </button>
            )}
            <div className='HuddleBar__actions'>
                <WithTooltip title={muteLabel}>
                    <button
                        className={classNames('btn btn-icon btn-sm', {'HuddleBar__button--muted': muted})}
                        aria-label={muteLabel}
                        aria-pressed={muted}
                        disabled={failed || detached}
                        onClick={toggleMute}
                    >
                        <i className={muted ? 'icon icon-microphone-off' : 'icon icon-microphone'}/>
                    </button>
                </WithTooltip>
                {huddle?.post_id && (
                    <WithTooltip title={threadLabel}>
                        <button
                            className='btn btn-icon btn-sm'
                            aria-label={threadLabel}
                            onClick={() => dispatch(selectPostById(huddle.post_id))}
                        >
                            <i className='icon icon-message-text-outline'/>
                        </button>
                    </WithTooltip>
                )}
                <WithTooltip title={leaveLabel}>
                    <button
                        className='btn btn-icon btn-sm HuddleBar__leave'
                        aria-label={leaveLabel}
                        onClick={leave}
                    >
                        <i className='icon icon-phone-hangup'/>
                    </button>
                </WithTooltip>
            </div>
        </div>
    );
}
