// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {Huddle, HuddleParticipant} from '@orlu/types/huddles';

import {Client4} from '@orlu/redux/client';
import {getCurrentUserId} from '@orlu/redux/selectors/entities/users';

import type {MyHuddle} from 'reducers/views/huddles';

import {ActionTypes} from 'utils/constants';

import type {ActionFuncAsync} from 'types/store';

export function fetchMyHuddles(): ActionFuncAsync {
    return async (dispatch, getState) => {
        try {
            const data = await Client4.getMyHuddles();
            const me = getCurrentUserId(getState());
            const own = data.find((h) => h.participants?.some((p) => p.user_id === me));
            const mine = own ? {huddleId: own.huddle.id, channelId: own.huddle.channel_id} : null;
            dispatch({type: ActionTypes.HUDDLES_FETCHED, data, mine});
            return {data};
        } catch (error) {
            return {error};
        }
    };
}

export const receivedHuddleStarted = (huddle: Huddle) => ({type: ActionTypes.HUDDLE_STARTED, data: huddle});

export const receivedHuddleEnded = (huddleId: string, channelId: string) => ({type: ActionTypes.HUDDLE_ENDED, huddleId, channelId});

// channelId is unused by the reducer: participants are keyed by huddle id.
// eslint-disable-next-line @typescript-eslint/no-unused-vars
export const receivedHuddleParticipant = (participant: HuddleParticipant, _channelId?: string) => ({type: ActionTypes.HUDDLE_PARTICIPANT_RECEIVED, data: participant});

export const setMyHuddle = (mine: MyHuddle | null) => ({type: ActionTypes.SET_MY_HUDDLE, data: mine});

export function removedHuddleParticipant(huddleId: string, userId: string): ActionFuncAsync {
    return async (dispatch, getState) => {
        dispatch({type: ActionTypes.HUDDLE_PARTICIPANT_REMOVED, huddleId, userId});
        const mine = getState().views.huddles.mine;
        if (mine?.huddleId === huddleId && userId === getCurrentUserId(getState())) {
            dispatch(setMyHuddle(null));
        }
        return {data: true};
    };
}
