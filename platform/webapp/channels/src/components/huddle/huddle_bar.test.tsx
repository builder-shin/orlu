// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {renderWithContext, screen, userEvent} from 'tests/react_testing_utils';

import HuddleBar from './huddle_bar';
import {HuddleControllerContext} from './huddle_controller';
import type {HuddleController} from './huddle_controller';

const huddle = {id: 'h1', channel_id: 'c1', team_id: 't1', creator_id: 'a', post_id: 'p1', create_at: 1, end_at: 0};
const participant = (userId: string, joinAt: number) => ({huddle_id: 'h1', user_id: userId, join_at: joinAt, leave_at: 0, last_seen_at: 0, muted: false, tracks: {mic: true}});

function makeController(overrides: Partial<HuddleController> = {}): HuddleController {
    return {join: jest.fn(), leave: jest.fn().mockResolvedValue(undefined), toggleMute: jest.fn(), muted: false, speaking: {}, failed: false, detached: false, ...overrides};
}

function renderBar(controller: HuddleController, mine = true, enabled = true) {
    return renderWithContext(
        <HuddleControllerContext.Provider value={controller}>
            <HuddleBar/>
        </HuddleControllerContext.Provider>,
        {
            entities: {
                general: {config: {EnableHuddles: String(enabled)}},
                channels: {channels: {c1: {id: 'c1', display_name: 'Town Square', type: 'O', team_id: 't1'}}},
            },
            views: {
                huddles: {
                    byChannel: {c1: huddle},
                    participants: {h1: {a: participant('a', 1), b: participant('b', 2)}},
                    mine: mine ? {huddleId: 'h1', channelId: 'c1'} : null,
                },
            },
        },
    );
}

describe('HuddleBar', () => {
    test('renders nothing when I am not in a huddle', () => {
        const {container} = renderBar(makeController(), false);
        expect(container).toBeEmptyDOMElement();
    });

    test('renders nothing when huddles are disabled', () => {
        const {container} = renderBar(makeController(), true, false);
        expect(container).toBeEmptyDOMElement();
    });

    test('marks only speaking participants', () => {
        renderBar(makeController({speaking: {a: true}}));
        expect(screen.getByTestId('huddleParticipant-a')).toHaveClass('HuddleBar__participant--speaking');
        expect(screen.getByTestId('huddleParticipant-b')).not.toHaveClass('HuddleBar__participant--speaking');
    });

    test('mute and leave buttons call the controller', async () => {
        const controller = makeController();
        renderBar(controller);
        await userEvent.click(screen.getByRole('button', {name: 'Mute'}));
        expect(controller.toggleMute).toHaveBeenCalled();
        await userEvent.click(screen.getByRole('button', {name: 'Leave huddle'}));
        expect(controller.leave).toHaveBeenCalled();
    });
});
