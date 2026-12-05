// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {Huddle, HuddleParticipant} from '@orlu/types/huddles';

import {ActionTypes} from 'utils/constants';

import huddles from './huddles';
import type {HuddlesState} from './huddles';

const huddle = {id: 'h1', channel_id: 'c1'} as Huddle;
const part = (userId: string, muted = false) => ({huddle_id: 'h1', user_id: userId, muted, join_at: 1} as HuddleParticipant);
const empty: HuddlesState = {byChannel: {}, participants: {}, mine: null};

describe('views/huddles reducer', () => {
    it('started sets byChannel', () => {
        const s = huddles(empty, {type: ActionTypes.HUDDLE_STARTED, data: huddle});
        expect(s.byChannel.c1).toEqual(huddle);
    });

    it('ended clears channel, participants and matching mine', () => {
        let s = huddles(empty, {type: ActionTypes.HUDDLE_STARTED, data: huddle});
        s = huddles(s, {type: ActionTypes.HUDDLE_PARTICIPANT_RECEIVED, data: part('u1')});
        s = huddles(s, {type: ActionTypes.SET_MY_HUDDLE, data: {huddleId: 'h1', channelId: 'c1'}});
        s = huddles(s, {type: ActionTypes.HUDDLE_ENDED, huddleId: 'h1', channelId: 'c1'});
        expect(s).toEqual(empty);
    });

    it('ended keeps mine of another huddle', () => {
        const mine = {huddleId: 'h2', channelId: 'c2'};
        const s = huddles({...empty, mine}, {type: ActionTypes.HUDDLE_ENDED, huddleId: 'h1', channelId: 'c1'});
        expect(s.mine).toEqual(mine);
    });

    it('ended keeps a newer huddle of the same channel', () => {
        const newer = {id: 'h2', channel_id: 'c1'} as Huddle;
        const s = huddles({...empty, byChannel: {c1: newer}}, {type: ActionTypes.HUDDLE_ENDED, huddleId: 'h1', channelId: 'c1'});
        expect(s.byChannel.c1).toEqual(newer);
    });

    it('participant received twice keeps one with latest value', () => {
        let s = huddles(empty, {type: ActionTypes.HUDDLE_PARTICIPANT_RECEIVED, data: part('u1')});
        s = huddles(s, {type: ActionTypes.HUDDLE_PARTICIPANT_RECEIVED, data: part('u1', true)});
        expect(Object.keys(s.participants.h1)).toEqual(['u1']);
        expect(s.participants.h1.u1.muted).toBe(true);
    });

    it('participant removed removes only that participant', () => {
        let s = huddles(empty, {type: ActionTypes.HUDDLE_PARTICIPANT_RECEIVED, data: part('u1')});
        s = huddles(s, {type: ActionTypes.HUDDLE_PARTICIPANT_RECEIVED, data: part('u2')});
        s = huddles(s, {type: ActionTypes.HUDDLE_PARTICIPANT_REMOVED, huddleId: 'h1', userId: 'u1'});
        expect(Object.keys(s.participants.h1)).toEqual(['u2']);
    });

    it('fetched replaces whole state', () => {
        const stale = huddles(empty, {type: ActionTypes.HUDDLE_STARTED, data: {id: 'old', channel_id: 'cOld'}});
        const s = huddles(stale, {
            type: ActionTypes.HUDDLES_FETCHED,
            data: [{huddle, participants: [part('u1')]}],
            mine: {huddleId: 'h1', channelId: 'c1'},
        });
        expect(s.byChannel).toEqual({c1: huddle});
        expect(Object.keys(s.participants)).toEqual(['h1']);
        expect(s.mine).toEqual({huddleId: 'h1', channelId: 'c1'});
    });
});
