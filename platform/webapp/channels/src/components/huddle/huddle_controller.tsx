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

    // In a huddle on the server but without working media here (gave up reconnecting, or restored after a reload).
    failed: boolean;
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
});

export const useHuddleController = () => useContext(HuddleControllerContext);

type Session = {
    huddleId: string;
    media: HuddleMedia;
    stream: MediaStream;
    heartbeat: ReturnType<typeof setInterval>;
    meters: Map<string, LevelMeter>;
    audios: Map<string, HTMLAudioElement>;
    subscribed: Set<string>;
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
    const [session, setSession] = useState<string | null>(null);
    const [joining, setJoining] = useState(false);
    const [muted, setMuted] = useState(false);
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

    const connect = useCallback(async (channelId: string): Promise<void> => {
        let stream: MediaStream;
        try {
            stream = await navigator.mediaDevices.getUserMedia({audio: {echoCancellation: true, noiseSuppression: true, autoGainControl: true}});
        } catch {
            toast(intl.formatMessage({id: 'huddle.mic_denied', defaultMessage: 'Allow microphone access to join the huddle.'}));
            return;
        }

        // The server moves us out of any other huddle; drop that media first.
        teardown();
        setJoining(true);

        // Rejoin once on its own; after that the huddle bar offers a rejoin button.
        const fail = (s?: Session) => {
            if (s && sessionRef.current !== s) {
                return;
            }
            teardown();
            if (!retried.current) {
                retried.current = true;
                connect(channelId);
            }
        };

        let res;
        try {
            res = await Client4.joinHuddle(channelId);
        } catch {
            stream.getTracks().forEach((t) => t.stop());
            setJoining(false);
            toast(intl.formatMessage({id: 'huddle.join_failed', defaultMessage: 'Couldn\'t join the huddle. Try again.'}));
            return;
        }

        dispatch(receivedHuddleStarted(res.huddle));
        res.participants.forEach((p) => dispatch(receivedHuddleParticipant(p)));
        dispatch(setMyHuddle({huddleId: res.huddle.id, channelId}));

        const huddleId = res.huddle.id;
        const media = new HuddleMedia(Client4, huddleId, res.ice_servers as RTCIceServer[]);
        const s: Session = {
            huddleId,
            media,
            stream,
            heartbeat: setInterval(() => Client4.huddleHeartbeat(huddleId).catch(noop), HEARTBEAT_MS),
            meters: new Map([[currentUserId, createLevelMeter(stream.getAudioTracks()[0])]]),
            audios: new Map(),
            subscribed: new Set(),
        };
        sessionRef.current = s;
        setMuted(false);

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

        try {
            await media.publishMic(stream);
            if (sessionRef.current === s) {
                setSession(huddleId);
                playHuddleSound('self');
            }
        } catch {
            fail(s);
        } finally {
            setJoining(false);
        }
    }, [currentUserId, dispatch, intl, teardown, toast]);

    const join = useCallback((channelId: string) => {
        retried.current = false;
        return connect(channelId);
    }, [connect]);

    const leave = useCallback(async () => {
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
        const next = !muted;
        s.media.setMuted(next);
        setMuted(next);
        Client4.patchHuddleMe(s.huddleId, {muted: next}).catch(noop);
    }, [muted]);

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
            if (p.user_id !== currentUserId && p.tracks?.mic && !s.subscribed.has(p.user_id)) {
                const userId = p.user_id;
                s.subscribed.add(userId);
                s.media.subscribe(userId).catch(() => s.subscribed.delete(userId));
            }
        }
        for (const userId of [...s.subscribed]) {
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
            teardown();
        };
    }, [teardown]);

    const failed = Boolean(mine) && session !== mine?.huddleId && !joining;
    const value = useMemo(() => ({join, leave, toggleMute, muted, speaking, failed}), [join, leave, toggleMute, muted, speaking, failed]);

    return (
        <HuddleControllerContext.Provider value={value}>
            {children}
        </HuddleControllerContext.Provider>
    );
}
