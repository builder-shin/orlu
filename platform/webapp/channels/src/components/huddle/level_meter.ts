// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

export type LevelMeter = {level(): number; stop(): void};

// Returns the track's RMS level in 0..1. Silent where Web Audio is missing (e.g. jsdom).
export function createLevelMeter(track: MediaStreamTrack): LevelMeter {
    if (typeof AudioContext === 'undefined') {
        return {level: () => 0, stop: () => undefined};
    }
    const ctx = new AudioContext();
    const analyser = ctx.createAnalyser();
    analyser.fftSize = 512;
    ctx.createMediaStreamSource(new MediaStream([track])).connect(analyser);
    const buf = new Float32Array(analyser.fftSize);

    return {
        level() {
            // Chrome may create the context suspended until a user gesture; resume whenever we can.
            if (ctx.state === 'suspended') {
                ctx.resume().catch(() => undefined);
            }
            analyser.getFloatTimeDomainData(buf);
            let sum = 0;
            for (const v of buf) {
                sum += v * v;
            }
            return Math.min(1, Math.sqrt(sum / buf.length));
        },
        stop() {
            ctx.close().catch(() => undefined);
        },
    };
}
