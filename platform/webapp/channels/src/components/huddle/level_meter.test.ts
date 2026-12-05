// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {createLevelMeter} from './level_meter';

describe('createLevelMeter', () => {
    const g = globalThis as unknown as Record<string, unknown>;
    const saved = {AudioContext: g.AudioContext, MediaStream: g.MediaStream};

    afterEach(() => {
        g.AudioContext = saved.AudioContext;
        g.MediaStream = saved.MediaStream;
    });

    test('returns RMS of the signal and closes the context on stop', () => {
        const close = jest.fn().mockResolvedValue(undefined);
        const analyser = {
            fftSize: 0,
            getFloatTimeDomainData: (buf: Float32Array) => buf.fill(0.5),
        };
        g.MediaStream = class {};
        g.AudioContext = class {
            createAnalyser = () => analyser;
            createMediaStreamSource = () => ({connect: jest.fn()});
            close = close;
        };

        const meter = createLevelMeter({} as MediaStreamTrack);
        expect(meter.level()).toBeCloseTo(0.5);
        meter.stop();
        expect(close).toHaveBeenCalled();
    });

    test('is silent without AudioContext', () => {
        g.AudioContext = undefined;
        const meter = createLevelMeter({} as MediaStreamTrack);
        expect(meter.level()).toBe(0);
        meter.stop();
    });
});
