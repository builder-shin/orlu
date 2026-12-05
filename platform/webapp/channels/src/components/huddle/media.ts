// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {Client4} from '@orlu/client';
import type {SessionDescription} from '@orlu/types/huddles';

export type HuddleApi = Pick<Client4, 'publishHuddleTracks' | 'subscribeHuddleTracks' | 'renegotiateHuddle' | 'closeHuddleTracks'>;

const MIC_TRACK = 'mic';

// A stuck TURN must not hang the queue; whatever candidates we have by then are sent.
const ICE_GATHER_TIMEOUT_MS = 3000;

export class HuddleMedia {
    private readonly pc: RTCPeerConnection;
    private queue: Promise<unknown> = Promise.resolve();
    private closed = false;
    private readonly midToUser = new Map<string, string>();
    private micTrack?: MediaStreamTrack;
    private remoteTrackCb?: (userId: string, track: MediaStreamTrack) => void;
    private failedCb?: () => void;
    private connectedCb?: () => void;

    constructor(
        private readonly api: HuddleApi,
        private readonly huddleId: string,
        iceServers: RTCIceServer[],
        createPeer: (c: RTCConfiguration) => RTCPeerConnection = (c) => new RTCPeerConnection(c),
    ) {
        this.pc = createPeer({iceServers, bundlePolicy: 'max-bundle'});
        this.pc.addEventListener('track', (e) => {
            const userId = e.transceiver.mid ? this.midToUser.get(e.transceiver.mid) : undefined;
            if (userId) {
                this.remoteTrackCb?.(userId, e.track);
            }
        });
        this.pc.addEventListener('connectionstatechange', () => {
            if (this.pc.connectionState === 'failed') {
                this.failedCb?.();
            } else if (this.pc.connectionState === 'connected') {
                this.connectedCb?.();
            }
        });
    }

    publishMic(stream: MediaStream): Promise<void> {
        const track = stream.getAudioTracks()[0];
        if (!track) {
            return Promise.reject(new Error('huddle: stream has no audio track'));
        }
        this.micTrack = track;
        return this.enqueue(async () => {
            const transceiver = this.pc.addTransceiver(track, {direction: 'sendonly'});
            await this.pc.setLocalDescription(await this.pc.createOffer());
            await this.waitForIceGathering();
            const res = await this.api.publishHuddleTracks(this.huddleId, {
                session_description: this.localDescription(),
                tracks: [{mid: transceiver.mid!, track_name: MIC_TRACK}],
            });
            const failed = res.tracks.find((t) => t.error);
            if (failed) {
                throw new Error(`huddle: publish failed: ${failed.error}`);
            }
            if (res.session_description) {
                await this.pc.setRemoteDescription(res.session_description as RTCSessionDescriptionInit);
            }
        });
    }

    subscribe(userId: string): Promise<void> {
        return this.enqueue(async () => {
            const res = await this.api.subscribeHuddleTracks(this.huddleId, {tracks: [{user_id: userId, track_name: MIC_TRACK}]});

            // Map before applying the offer: the track event fires during setRemoteDescription.
            for (const t of res.tracks) {
                if (!t.error && t.mid) {
                    this.midToUser.set(t.mid, t.user_id);
                }
            }
            if (!res.session_description) {
                return;
            }
            await this.pc.setRemoteDescription(res.session_description as RTCSessionDescriptionInit);
            await this.pc.setLocalDescription(await this.pc.createAnswer());
            await this.waitForIceGathering();
            await this.api.renegotiateHuddle(this.huddleId, this.localDescription());
        });
    }

    // Only closes the pulled tracks; our own mic is removed by leaving the huddle.
    unsubscribe(userId: string): Promise<void> {
        return this.enqueue(async () => {
            const mids = [...this.midToUser].filter(([, u]) => u === userId).map(([mid]) => mid);
            if (!mids.length) {
                return;
            }
            for (const t of this.pc.getTransceivers()) {
                if (t.mid && mids.includes(t.mid)) {
                    t.stop();
                }
            }
            await this.pc.setLocalDescription(await this.pc.createOffer());
            const res = await this.api.closeHuddleTracks(this.huddleId, {mids, session_description: this.localDescription()});
            if (res.session_description) {
                await this.pc.setRemoteDescription(res.session_description as RTCSessionDescriptionInit);
            }
            mids.forEach((mid) => this.midToUser.delete(mid));
        });
    }

    setMuted(muted: boolean) {
        if (this.micTrack) {
            this.micTrack.enabled = !muted;
        }
    }

    onRemoteTrack(cb: (userId: string, track: MediaStreamTrack) => void) {
        this.remoteTrackCb = cb;
    }

    onConnectionFailed(cb: () => void) {
        this.failedCb = cb;
    }

    onConnected(cb: () => void) {
        this.connectedCb = cb;
    }

    close() {
        this.closed = true;
        this.midToUser.clear();
        this.pc.close();
    }

    private enqueue<T>(fn: () => Promise<T>): Promise<T> {
        const run = this.queue.then(async () => {
            if (this.closed) {
                throw new Error('huddle: media closed');
            }
            try {
                return await fn();
            } catch (e) {
                // Leave signaling stable so the next operation can start a fresh exchange.
                if (!this.closed && this.pc.signalingState !== 'stable') {
                    await this.pc.setLocalDescription({type: 'rollback'}).catch(() => undefined);
                }
                throw e;
            }
        });
        this.queue = run.catch(() => undefined);
        return run;
    }

    private waitForIceGathering(): Promise<void> {
        if (this.pc.iceGatheringState === 'complete') {
            return Promise.resolve();
        }
        return new Promise((resolve) => {
            const done = () => {
                clearTimeout(timer);
                this.pc.removeEventListener('icegatheringstatechange', check);
                resolve();
            };
            const check = () => {
                if (this.pc.iceGatheringState === 'complete') {
                    done();
                }
            };
            const timer = setTimeout(done, ICE_GATHER_TIMEOUT_MS);
            this.pc.addEventListener('icegatheringstatechange', check);
        });
    }

    private localDescription(): SessionDescription {
        const d = this.pc.localDescription!;
        return {type: d.type, sdp: d.sdp};
    }
}
