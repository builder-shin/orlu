// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {HuddleSDPResponse, HuddleSubscribeRequest} from '@orlu/types/huddles';

import {HuddleMedia} from './media';
import type {HuddleApi} from './media';

type Desc = {type: string; sdp?: string};

class FakeTransceiver {
    mid: string | null = null;
    stopped = false;
    constructor(public sender: {track: MediaStreamTrack | null}) {}
    stop() {
        this.stopped = true;
    }
}

class FakePeer extends EventTarget {
    signalingState = 'stable';
    iceGatheringState = 'complete';
    connectionState = 'new';
    localDescription: Desc | null = null;
    remoteDescription: Desc | null = null;
    transceivers: FakeTransceiver[] = [];
    closed = false;
    private nextMid = 0;

    addTransceiver(track: MediaStreamTrack | null) {
        const t = new FakeTransceiver({track});
        this.transceivers.push(t);
        return t;
    }
    getTransceivers() {
        return this.transceivers;
    }
    async createOffer() {
        return {type: 'offer', sdp: 'local-offer'};
    }
    async createAnswer() {
        return {type: 'answer', sdp: 'local-answer'};
    }
    async setLocalDescription(d: Desc) {
        if (d.type === 'rollback') {
            this.signalingState = 'stable';
            return;
        }
        this.localDescription = d;
        this.signalingState = d.type === 'offer' ? 'have-local-offer' : 'stable';
        for (const t of this.transceivers) {
            if (t.mid === null) {
                t.mid = String(this.nextMid++);
            }
        }
    }
    async setRemoteDescription(d: Desc) {
        this.remoteDescription = d;
        this.signalingState = d.type === 'offer' ? 'have-remote-offer' : 'stable';
    }
    close() {
        this.closed = true;
    }
    fireTrack(mid: string, track: MediaStreamTrack) {
        this.dispatchEvent(Object.assign(new Event('track'), {transceiver: {mid}, track}));
    }
    setConnectionState(s: string) {
        this.connectionState = s;
        this.dispatchEvent(new Event('connectionstatechange'));
    }
}

const sdpResponse = (over: Partial<HuddleSDPResponse> = {}): HuddleSDPResponse => ({
    session_description: {type: 'offer', sdp: 'sfu-offer'},
    tracks: [],
    requires_immediate_renegotiation: true,
    ...over,
});

function setup() {
    const peer = new FakePeer();
    const api = {
        publishHuddleTracks: jest.fn().mockResolvedValue(sdpResponse({session_description: {type: 'answer', sdp: 'sfu-answer'}, requires_immediate_renegotiation: false})),
        subscribeHuddleTracks: jest.fn(),
        renegotiateHuddle: jest.fn().mockResolvedValue({status: 'OK'}),
        closeHuddleTracks: jest.fn().mockResolvedValue(sdpResponse({session_description: {type: 'answer', sdp: 'sfu-answer'}, requires_immediate_renegotiation: false})),
    };
    const media = new HuddleMedia(api as unknown as HuddleApi, 'h1', [], () => peer as unknown as RTCPeerConnection);
    return {peer, api, media};
}

const fakeTrack = () => ({kind: 'audio', enabled: true}) as unknown as MediaStreamTrack;
const fakeStream = (track: MediaStreamTrack) => ({getAudioTracks: () => [track]}) as unknown as MediaStream;

describe('HuddleMedia', () => {
    test('serializes operations', async () => {
        const {api, media} = setup();
        const order: string[] = [];
        api.subscribeHuddleTracks.mockImplementation(async (_h: string, body: HuddleSubscribeRequest) => {
            const u = body.tracks[0].user_id;
            order.push(`subscribe:${u}`);
            return sdpResponse({tracks: [{mid: u === 'a' ? '1' : '2', track_name: 'mic', user_id: u}]});
        });
        api.renegotiateHuddle.mockImplementation(async () => {
            await new Promise((r) => setTimeout(r, 10));
            order.push('renegotiate');
            return {status: 'OK'};
        });

        await Promise.all([media.subscribe('a'), media.subscribe('b')]);

        expect(order).toEqual(['subscribe:a', 'renegotiate', 'subscribe:b', 'renegotiate']);
    });

    test('maps mid to user', async () => {
        const {peer, api, media} = setup();
        api.subscribeHuddleTracks.mockResolvedValue(sdpResponse({tracks: [{mid: '1', track_name: 'mic', user_id: 'a'}]}));
        const cb = jest.fn();
        media.onRemoteTrack(cb);

        await media.subscribe('a');
        const track = fakeTrack();
        peer.fireTrack('1', track);

        expect(cb).toHaveBeenCalledWith('a', track);
        expect(peer.remoteDescription).toEqual({type: 'offer', sdp: 'sfu-offer'});
        expect(api.renegotiateHuddle).toHaveBeenCalledWith('h1', {type: 'answer', sdp: 'local-answer'});
    });

    test('skips failed track', async () => {
        const {peer, api, media} = setup();
        api.subscribeHuddleTracks.mockResolvedValue(sdpResponse({
            session_description: undefined,
            tracks: [{mid: '', track_name: 'mic', user_id: 'a', error: 'not_published'}],
        }));
        const cb = jest.fn();
        media.onRemoteTrack(cb);

        await media.subscribe('a');
        peer.fireTrack('', fakeTrack());

        expect(cb).not.toHaveBeenCalled();
        expect(peer.remoteDescription).toBeNull();
        expect(api.renegotiateHuddle).not.toHaveBeenCalled();
    });

    test('setMuted toggles enabled', async () => {
        const {media} = setup();
        const track = fakeTrack();
        await media.publishMic(fakeStream(track));

        media.setMuted(true);
        expect(track.enabled).toBe(false);
        media.setMuted(false);
        expect(track.enabled).toBe(true);
    });

    test('publishMic sends sendonly offer with mic mid and applies answer', async () => {
        const {peer, api, media} = setup();
        await media.publishMic(fakeStream(fakeTrack()));

        expect(api.publishHuddleTracks).toHaveBeenCalledWith('h1', {
            session_description: {type: 'offer', sdp: 'local-offer'},
            tracks: [{mid: '0', track_name: 'mic'}],
        });
        expect(peer.remoteDescription).toEqual({type: 'answer', sdp: 'sfu-answer'});
        expect(peer.signalingState).toBe('stable');
    });

    test('unsubscribe closes only that user mid', async () => {
        const {peer, api, media} = setup();
        await media.publishMic(fakeStream(fakeTrack()));
        api.subscribeHuddleTracks.mockImplementation(async (_h: string, body: HuddleSubscribeRequest) => {
            const u = body.tracks[0].user_id;
            peer.addTransceiver(null);
            await Promise.resolve();
            const mid = u === 'a' ? '1' : '2';
            peer.transceivers[peer.transceivers.length - 1].mid = mid;
            return sdpResponse({tracks: [{mid, track_name: 'mic', user_id: u}]});
        });
        await media.subscribe('a');
        await media.subscribe('b');
        const cb = jest.fn();
        media.onRemoteTrack(cb);

        await media.unsubscribe('a');

        expect(api.closeHuddleTracks).toHaveBeenCalledWith('h1', {mids: ['1'], session_description: {type: 'offer', sdp: 'local-offer'}});
        expect(peer.transceivers.map((t) => [t.mid, t.stopped])).toEqual([['0', false], ['1', true], ['2', false]]);
        expect(peer.remoteDescription).toEqual({type: 'answer', sdp: 'sfu-answer'});

        peer.fireTrack('1', fakeTrack());
        peer.fireTrack('2', fakeTrack());
        expect(cb).toHaveBeenCalledTimes(1);
        expect(cb.mock.calls[0][0]).toBe('b');
    });

    test('unsubscribe of unknown user does nothing', async () => {
        const {api, media} = setup();
        await media.unsubscribe('nobody');
        expect(api.closeHuddleTracks).not.toHaveBeenCalled();
    });

    test('queue continues after a failed operation', async () => {
        const {peer, api, media} = setup();
        api.publishHuddleTracks.mockRejectedValueOnce(new Error('boom'));
        api.subscribeHuddleTracks.mockResolvedValue(sdpResponse({tracks: [{mid: '1', track_name: 'mic', user_id: 'a'}]}));

        const first = media.publishMic(fakeStream(fakeTrack()));
        const second = media.subscribe('a');

        await expect(first).rejects.toThrow('boom');
        await expect(second).resolves.toBeUndefined();
        expect(api.renegotiateHuddle).toHaveBeenCalled();
        expect(peer.signalingState).toBe('stable');
    });

    test('close stops the peer and rejects queued work', async () => {
        const {peer, api, media} = setup();
        let release: () => void = () => {};
        api.subscribeHuddleTracks.mockImplementation(() => new Promise((r) => {
            release = () => r(sdpResponse({session_description: undefined}));
        }));

        const first = media.subscribe('a');
        const second = media.subscribe('b');
        await Promise.resolve();
        media.close();
        release();

        await first;
        await expect(second).rejects.toThrow();
        expect(peer.closed).toBe(true);
        expect(api.subscribeHuddleTracks).toHaveBeenCalledTimes(1);
    });

    test('reports connection failure', () => {
        const {peer, media} = setup();
        const cb = jest.fn();
        media.onConnectionFailed(cb);

        peer.setConnectionState('connected');
        expect(cb).not.toHaveBeenCalled();
        peer.setConnectionState('failed');
        expect(cb).toHaveBeenCalledTimes(1);
    });

    test('reports connection established', () => {
        const {peer, media} = setup();
        const cb = jest.fn();
        media.onConnected(cb);

        peer.setConnectionState('connecting');
        expect(cb).not.toHaveBeenCalled();
        peer.setConnectionState('connected');
        expect(cb).toHaveBeenCalledTimes(1);
    });

    test('does not hang when ICE gathering never completes', async () => {
        jest.useFakeTimers();
        try {
            const {peer, api, media} = setup();
            peer.iceGatheringState = 'gathering';
            const p = media.publishMic(fakeStream(fakeTrack()));
            await jest.advanceTimersByTimeAsync(3000);
            await p;
            expect(api.publishHuddleTracks).toHaveBeenCalled();
        } finally {
            jest.useRealTimers();
        }
    });
});
