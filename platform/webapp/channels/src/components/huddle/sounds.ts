// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

export type HuddleSound = 'self' | 'join' | 'leave';

// Two short tones each: rising when someone arrives, falling when someone leaves.
const TONES: Record<HuddleSound, number[]> = {
    self: [660, 990],
    join: [520, 780],
    leave: [780, 520],
};

const TONE_SECONDS = 0.12;

let ctx: AudioContext | undefined;

export function playHuddleSound(sound: HuddleSound) {
    if (typeof AudioContext === 'undefined') {
        return;
    }
    ctx ??= new AudioContext();
    if (ctx.state === 'suspended') {
        ctx.resume().catch(() => undefined);
    }
    TONES[sound].forEach((freq, i) => {
        const osc = ctx!.createOscillator();
        const gain = ctx!.createGain();
        const start = ctx!.currentTime + (i * TONE_SECONDS);
        osc.frequency.value = freq;
        gain.gain.setValueAtTime(0.08, start);
        gain.gain.exponentialRampToValueAtTime(0.001, start + TONE_SECONDS);
        osc.connect(gain).connect(ctx!.destination);
        osc.start(start);
        osc.stop(start + TONE_SECONDS);
    });
}
