// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {Client4} from '@orlu/redux/client';

import {act, renderWithContext} from 'tests/react_testing_utils';

import {HuddleControllerProvider, useHuddleController} from './huddle_controller';
import type {HuddleController} from './huddle_controller';
import {HuddleMedia} from './media';

jest.mock('./media');

const huddle = {id: 'h1', channel_id: 'c1', team_id: 't1', creator_id: 'me', post_id: 'p1', create_at: 1, end_at: 0};

describe('HuddleControllerProvider', () => {
    let track: {stop: jest.Mock; enabled: boolean};
    let ctl: HuddleController;

    const Probe = () => {
        ctl = useHuddleController();
        return null;
    };

    beforeEach(() => {
        jest.mocked(HuddleMedia).mockClear();
        jest.mocked(HuddleMedia.prototype.publishMic).mockResolvedValue(undefined);
        track = {stop: jest.fn(), enabled: true};
        const stream = {getTracks: () => [track], getAudioTracks: () => [track]};
        Object.defineProperty(navigator, 'mediaDevices', {
            configurable: true,
            value: {getUserMedia: jest.fn().mockResolvedValue(stream)},
        });
        jest.spyOn(Client4, 'joinHuddle').mockResolvedValue({huddle, participants: [], ice_servers: []});
        jest.spyOn(Client4, 'leaveHuddle').mockResolvedValue({status: 'OK'});
        jest.spyOn(Client4, 'patchHuddleMe').mockResolvedValue({status: 'OK'});
        jest.spyOn(Client4, 'huddleHeartbeat').mockResolvedValue({status: 'OK'});
        renderWithContext(
            <HuddleControllerProvider>
                <Probe/>
            </HuddleControllerProvider>,
            {entities: {general: {config: {EnableHuddles: 'true'}}, users: {currentUserId: 'me'}}},
        );
    });

    afterEach(() => {
        jest.restoreAllMocks();
    });

    test('a second join while one is in flight is ignored', async () => {
        await act(async () => {
            await Promise.all([ctl.join('c1'), ctl.join('c1')]);
        });
        expect(Client4.joinHuddle).toHaveBeenCalledTimes(1);
        expect(HuddleMedia).toHaveBeenCalledTimes(1);
    });

    test('leave stops the mic and closes the media', async () => {
        await act(() => ctl.join('c1'));
        await act(() => ctl.leave());
        expect(track.stop).toHaveBeenCalled();
        expect(jest.mocked(HuddleMedia).mock.instances[0].close).toHaveBeenCalled();
        expect(Client4.leaveHuddle).toHaveBeenCalledWith('h1');
    });

    test('leaving during the join undoes it and releases the mic', async () => {
        let resolveJoin: (v: Awaited<ReturnType<typeof Client4.joinHuddle>>) => void = () => undefined;
        jest.mocked(Client4.joinHuddle).mockReturnValue(new Promise((r) => {
            resolveJoin = r;
        }));
        let joining: Promise<void> = Promise.resolve();
        await act(async () => {
            joining = ctl.join('c1');
        });
        await act(() => ctl.leave());
        await act(async () => {
            resolveJoin({huddle, participants: [], ice_servers: []});
            await joining;
        });
        expect(track.stop).toHaveBeenCalled();
        expect(HuddleMedia).not.toHaveBeenCalled();
        expect(Client4.leaveHuddle).toHaveBeenCalledWith('h1');
    });

    test('the automatic rejoin keeps the user muted', async () => {
        await act(() => ctl.join('c1'));
        act(() => ctl.toggleMute());
        const failed = jest.mocked(HuddleMedia.prototype.onConnectionFailed).mock.calls[0][0];
        await act(async () => {
            failed();
        });
        await act(async () => undefined);

        expect(Client4.joinHuddle).toHaveBeenCalledTimes(2);
        const second = jest.mocked(HuddleMedia).mock.instances[1];
        expect(second.setMuted).toHaveBeenLastCalledWith(true);
        expect(Client4.patchHuddleMe).toHaveBeenLastCalledWith('h1', {muted: true});
        expect(ctl.muted).toBe(true);
    });
});
