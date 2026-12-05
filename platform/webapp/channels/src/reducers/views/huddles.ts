// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {Huddle, HuddleParticipant} from '@orlu/types/huddles';

import {UserTypes} from '@orlu/redux/action_types';

import {ActionTypes} from 'utils/constants';

import type {MMAction} from 'types/store';

export type MyHuddle = {huddleId: string; channelId: string};

export type HuddlesState = {
    byChannel: Record<string, Huddle>;
    participants: Record<string, Record<string, HuddleParticipant>>;
    mine: MyHuddle | null;
};

const initialState: HuddlesState = {byChannel: {}, participants: {}, mine: null};

export default function huddles(state: HuddlesState = initialState, action: MMAction): HuddlesState {
    switch (action.type) {
    case ActionTypes.HUDDLE_STARTED:
        return {...state, byChannel: {...state.byChannel, [action.data.channel_id]: action.data}};
    case ActionTypes.HUDDLE_ENDED: {
        const byChannel = {...state.byChannel};

        // A newer huddle may already have started in the channel.
        if (byChannel[action.channelId]?.id === action.huddleId) {
            delete byChannel[action.channelId];
        }
        const participants = {...state.participants};
        delete participants[action.huddleId];
        return {
            byChannel,
            participants,
            mine: state.mine?.huddleId === action.huddleId ? null : state.mine,
        };
    }
    case ActionTypes.HUDDLE_PARTICIPANT_RECEIVED: {
        const p: HuddleParticipant = action.data;
        return {...state, participants: {...state.participants, [p.huddle_id]: {...state.participants[p.huddle_id], [p.user_id]: p}}};
    }
    case ActionTypes.HUDDLE_PARTICIPANT_REMOVED: {
        const rest = {...state.participants[action.huddleId]};
        delete rest[action.userId];
        return {...state, participants: {...state.participants, [action.huddleId]: rest}};
    }
    case ActionTypes.HUDDLES_FETCHED: {
        const byChannel: HuddlesState['byChannel'] = {};
        const participants: HuddlesState['participants'] = {};
        for (const {huddle, participants: list} of action.data as Array<{huddle: Huddle; participants: HuddleParticipant[]}>) {
            byChannel[huddle.channel_id] = huddle;
            participants[huddle.id] = Object.fromEntries((list || []).map((p) => [p.user_id, p]));
        }
        return {byChannel, participants, mine: action.mine};
    }
    case ActionTypes.SET_MY_HUDDLE:
        return {...state, mine: action.data};
    case UserTypes.LOGOUT_SUCCESS:
        return initialState;
    default:
        return state;
    }
}
