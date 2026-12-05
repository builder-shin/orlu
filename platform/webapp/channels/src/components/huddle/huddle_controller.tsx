// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {createContext, useCallback, useContext, useEffect, useMemo, useRef, useState} from 'react';
import {useIntl} from 'react-intl';
import {useDispatch, useSelector} from 'react-redux';

import {Client4} from '@orlu/redux/client';
import {getCurrentUserId} from '@orlu/redux/selectors/entities/users';

import {receivedHuddleParticipant, receivedHuddleStarted, setMyHuddle} from 'actions/huddles';
import {openModal} from 'actions/views/modals';
import {getMyHuddle} from 'selectors/huddles';

import InfoToast from 'components/info_toast/info_toast';

import {ModalIdentifiers} from 'utils/constants';

import type {GlobalState} from 'types/store';

import {createLevelMeter} from './level_meter';
import type {LevelMeter} from './level_meter';
import {HuddleMedia} from './media';
import {playHuddleSound} from './sounds';

export type HuddleController = {
    join(channelId: string): Promise<void>;
    leave(): Promise<void>;
    toggleMute(): void;
    muted: boolean;
    speaking: Record<string, boolean>;

    // In a huddle on the server but no media here: failed = gave up reconnecting; detached = never connected in
    // this tab (another tab has it, or restored after a reload).
    failed: boolean;
    detached: boolean;
};

const HEARTBEAT_MS = 15000;
const METER_MS = 150;
const SPEAKING_LEVEL = 0.04;

const noop = () => undefined;
const asyncNoop = () => Promise.resolve();

export const HuddleControllerContext = createContext<HuddleController>({
    join: asyncNoop,
    leave: asyncNoop,
    toggleMute: noop,
    muted: false,
    speaking: {},
    failed: false,
    detached: false,
});

export const useHuddleController = () => useContext(HuddleControllerContext);

type Session = {
    huddleId: string;
    media: HuddleMedia;
    stream: MediaStream;
    heartbeat: ReturnType<typeof setInterval>;
    meters: Map<string, LevelMeter>;
    audios: Map<string, HTMLAudioElement>;

    // user id -> join_at of the participation we pulled from; a new join_at is a new Cloudflare session.
    subscribed: Map<string, number>;
    knownIds?: Set<string>;
};

function dropRemote(s: Session, userId: string) {
    s.subscribed.delete(userId);
    s.meters.get(userId)?.stop();
    s.meters.delete(userId);
    const audio = s.audios.get(userId);
    if (audio) {
        audio.srcObject = null;
    }
    s.audios.delete(userId);
}

const sameKeys = (a: Record<string, boolean>, b: Record<string, boolean>) => {
    const ak = Object.keys(a);
    return ak.length === Object.keys(b).length && ak.every((k) => b[k]);
};

export function HuddleControllerProvider({children}: {children: React.ReactNode}) {
    const dispatch = useDispatch();
    const intl = useIntl();
    const currentUserId = useSelector(getCurrentUserId);
    const mine = useSelector(getMyHuddle);
    const participantMap = useSelector((state: GlobalState) => (mine ? state.views.huddles.participants[mine.huddleId] : undefined));

    const sessionRef = useRef<Session | null>(null);
    const retried = useRef(false);
    const joiningRef = useRef(false);
    const mutedRef = useRef(false);

    // Bumped by leave and unmount so an in-flight connect drops what it got instead of installing it.
    const generation = useRef(0);
    const [session, setSession] = useState<string | null>(null);
    const [joining, setJoining] = useState(false);
    const [gaveUp, setGaveUp] = useState(false);
    const [muted, setMutedState] = useState(false);
    const setMuted = useCallback((m: boolean) => {
        mutedRef.current = m;
        setMutedState(m);
    }, []);
    const [speaking, setSpeaking] = useState<Record<string, boolean>>({});

    const toast = useCallback((message: string) => {
        dispatch(openModal({modalId: ModalIdentifiers.INFO_TOAST, dialogType: InfoToast, dialogProps: {content: {message}}}));
    }, [dispatch]);

    // Local only: the server side is handled by leave, by joining elsewhere, or by the sweeper.
    const teardown = useCallback(() => {
        const s = sessionRef.current;
        if (!s) {
            return;
        }
        sessionRef.current = null;
        clearInterval(s.heartbeat);
        s.media.close();
        s.stream.getTracks().forEach((t) => t.stop());
        [...s.meters.keys()].forEach((userId) => dropRemote(s, userId));
        [...s.audios.keys()].forEach((userId) => dropRemote(s, userId));
        setSession(null);
        setSpeaking({});
    }, []);

    // retry: the automatic rejoin after a failure, which keeps the user's mute state.
    const connect = useCallback(async (channelId: string, retry = false): Promise<void> => {
        if (joiningRef.current) {
            return;
        }
        joiningRef.current = true;
        setJoining(true);
        setGaveUp(false);
        const gen = generation.current;
        const startMuted = retry && mutedRef.current;
        let failedSession: Session | undefined;

        // Rejoin once on its own; after that the huddle bar offers a rejoin button.
        const fail = (s: Session) => {
            if (sessionRef.current !== s) {
                return;
            }
            teardown();
            if (retried.current) {
                setGaveUp(true);
            } else {
                retried.current = true;
                connect(channelId, true);
            }
        };

        try {
            let stream: MediaStream;
            try {
                stream = await navigator.mediaDevices.getUserMedia({audio: {echoCancellation: true, noiseSuppression: true, autoGainControl: true}});
            } catch {
                toast(intl.formatMessage({id: 'huddle.mic_denied', defaultMessage: 'Allow microphone access to join the huddle.'}));
                return;
            }
            if (gen !== generation.current) {
                stream.getTracks().forEach((t) => t.stop());
                return;
            }

            // The server moves us out of any other huddle; drop that media first.
            teardown();

            let res;
            try {
                res = await Client4.joinHuddle(channelId);
            } catch {
                stream.getTracks().forEach((t) => t.stop());
                toast(intl.formatMessage({id: 'huddle.join_failed', defaultMessage: 'Couldn\'t join the huddle. Try again.'}));
                return;
            }
            const huddleId = res.huddle.id;
            if (gen !== generation.current) {
                // Left (or unmounted) while the join was on its way: undo it.
                stream.getTracks().forEach((t) => t.stop());
                Client4.leaveHuddle(huddleId).catch(noop);
                return;
            }

            dispatch(receivedHuddleStarted(res.huddle));
            res.participants.forEach((p) => dispatch(receivedHuddleParticipant(p)));
            dispatch(setMyHuddle({huddleId, channelId}));

            const media = new HuddleMedia(Client4, huddleId, res.ice_servers as RTCIceServer[]);
            const s: Session = {
                huddleId,
                media,
                stream,
                heartbeat: setInterval(() => Client4.huddleHeartbeat(huddleId).catch((err) => {
                    // Removed from the channel or the huddle is gone; its channel events may no longer reach us.
                    if ((err?.status_code === 403 || err?.status_code === 404) && sessionRef.current === s) {
                        teardown();
                        dispatch(setMyHuddle(null));
                    }
                }), HEARTBEAT_MS),
                meters: new Map([[currentUserId, createLevelMeter(stream.getAudioTracks()[0])]]),
                audios: new Map(),
                subscribed: new Map(),
            };
            sessionRef.current = s;
            media.setMuted(startMuted);
            setMuted(startMuted);
            if (startMuted) {
                Client4.patchHuddleMe(huddleId, {muted: true}).catch(noop);
            }

            media.onRemoteTrack((userId, track) => {
                if (sessionRef.current !== s) {
                    return;
                }
                s.meters.get(userId)?.stop();
                const audio = s.audios.get(userId) ?? new Audio();
                audio.autoplay = true;
                audio.srcObject = new MediaStream([track]);
                audio.play().catch(noop);
                s.audios.set(userId, audio);
                s.meters.set(userId, createLevelMeter(track));
            });
            media.onConnectionFailed(() => fail(s));

            // Only a peer that actually connected earns another automatic rejoin; publish succeeds before ICE does.
            media.onConnected(() => {
                if (sessionRef.current === s) {
                    retried.current = false;
                }
            });

            try {
                await media.publishMic(stream);
                if (sessionRef.current === s) {
                    setSession(huddleId);
                    playHuddleSound('self');
                }
            } catch {
                failedSession = s;
            }
        } finally {
            joiningRef.current = false;
            setJoining(false);
        }

        // After the finally, so the retry isn't blocked by this attempt's in-flight flag.
        if (failedSession) {
            fail(failedSession);
        } else if (retry && !sessionRef.current) {
            setGaveUp(true);
        }
    }, [currentUserId, dispatch, intl, setMuted, teardown, toast]);

    const join = useCallback((channelId: string) => {
        if (joiningRef.current) {
            return Promise.resolve();
        }
        retried.current = false;
        return connect(channelId);
    }, [connect]);

    const leave = useCallback(async () => {
        generation.current++;
        if (!mine) {
            return;
        }
        teardown();
        dispatch(setMyHuddle(null));
        await Client4.leaveHuddle(mine.huddleId).catch(noop);
    }, [dispatch, mine, teardown]);

    const toggleMute = useCallback(() => {
        const s = sessionRef.current;
        if (!s) {
            return;
        }
        const next = !mutedRef.current;
        s.media.setMuted(next);
        setMuted(next);
        Client4.patchHuddleMe(s.huddleId, {muted: next}).catch(noop);
    }, [setMuted]);

    // My huddle ended or I was removed elsewhere: stop the local media.
    useEffect(() => {
        if (sessionRef.current && sessionRef.current.huddleId !== mine?.huddleId) {
            teardown();
        }
    }, [mine, teardown]);

    // Follow the participant list: pull newly published mics, drop people who left, play join/leave tones.
    useEffect(() => {
        const s = sessionRef.current;
        if (!s || s.huddleId !== session) {
            return;
        }
        const present = participantMap || {};
        for (const p of Object.values(present)) {
            const userId = p.user_id;
            const joinAt = s.subscribed.get(userId);
            if (joinAt !== undefined && joinAt !== p.join_at) {
                // They rejoined: what we pulled belongs to their old session.
                dropRemote(s, userId);
                s.media.unsubscribe(userId).catch(noop);
            }
            if (userId !== currentUserId && p.tracks?.mic && !s.subscribed.has(userId)) {
                const joined = p.join_at;
                s.subscribed.set(userId, joined);
                s.media.subscribe(userId).catch(() => {
                    // A newer subscribe for their next join may have replaced this one.
                    if (s.subscribed.get(userId) === joined) {
                        s.subscribed.delete(userId);
                    }
                });
            }
        }
        for (const userId of [...s.subscribed.keys()]) {
            if (!present[userId]) {
                dropRemote(s, userId);
                s.media.unsubscribe(userId).catch(noop);
            }
        }

        const ids = new Set(Object.keys(present).filter((id) => id !== currentUserId));
        if (s.knownIds) {
            if ([...ids].some((id) => !s.knownIds!.has(id))) {
                playHuddleSound('join');
            } else if ([...s.knownIds].some((id) => !ids.has(id))) {
                playHuddleSound('leave');
            }
        }
        s.knownIds = ids;
    }, [session, participantMap, currentUserId]);

    useEffect(() => {
        if (!session) {
            return undefined;
        }
        const timer = setInterval(() => {
            const s = sessionRef.current;
            if (!s) {
                return;
            }
            const next: Record<string, boolean> = {};
            s.meters.forEach((meter, userId) => {
                if (meter.level() > SPEAKING_LEVEL) {
                    next[userId] = true;
                }
            });
            setSpeaking((prev) => (sameKeys(prev, next) ? prev : next));
        }, METER_MS);
        return () => clearInterval(timer);
    }, [session]);

    // sendBeacon can't send the X-Requested-With header the cookie session needs, so use a keepalive fetch.
    // If it doesn't make it, the server sweeper removes us after missed heartbeats.
    useEffect(() => {
        const gen = generation;
        const onPageHide = () => {
            const s = sessionRef.current;
            if (!s) {
                return;
            }
            fetch(`${Client4.getBaseRoute()}/huddles/${encodeURIComponent(s.huddleId)}/leave`, {
                ...Client4.getOptions({method: 'post'}),
                keepalive: true,
                credentials: 'include',
            }).catch(noop);
        };
        window.addEventListener('pagehide', onPageHide);
        return () => {
            window.removeEventListener('pagehide', onPageHide);
            gen.current++;
            teardown();
        };
    }, [teardown]);

    const noMedia = Boolean(mine) && session !== mine?.huddleId && !joining;
    const failed = noMedia && gaveUp;
    const detached = noMedia && !gaveUp;
    const value = useMemo(() => ({join, leave, toggleMute, muted, speaking, failed, detached}), [join, leave, toggleMute, muted, speaking, failed, detached]);

    return (
        <HuddleControllerContext.Provider value={value}>
            {children}
        </HuddleControllerContext.Provider>
    );
}
