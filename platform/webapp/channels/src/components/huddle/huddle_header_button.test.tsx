// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {renderWithContext, screen, userEvent} from 'tests/react_testing_utils';

import {HuddleControllerContext} from './huddle_controller';
import type {HuddleController} from './huddle_controller';
import HuddleHeaderButton from './huddle_header_button';

const huddle = {id: 'h1', channel_id: 'c1', team_id: 't1', creator_id: 'u1', post_id: 'p1', create_at: 1, end_at: 0};
const participant = (userId: string, joinAt: number) => ({huddle_id: 'h1', user_id: userId, join_at: joinAt, leave_at: 0, last_seen_at: 0, muted: false, tracks: null});

function makeController(): HuddleController {
    return {join: jest.fn().mockResolvedValue(undefined), leave: jest.fn(), toggleMute: jest.fn(), muted: false, speaking: {}, failed: false, detached: false};
}

function renderButton(controller: HuddleController, {enabled = true, withHuddle = false} = {}) {
    return renderWithContext(
        <HuddleControllerContext.Provider value={controller}>
            <HuddleHeaderButton channelId='c1'/>
        </HuddleControllerContext.Provider>,
        {
            entities: {general: {config: {EnableHuddles: enabled ? 'true' : 'false'}}},
            views: {
                huddles: withHuddle ? {
                    byChannel: {c1: huddle},
                    participants: {h1: {a: participant('a', 1), b: participant('b', 2)}},
                    mine: null,
                } : {byChannel: {}, participants: {}, mine: null},
            },
        },
    );
}

describe('HuddleHeaderButton', () => {
    test('renders nothing when huddles are disabled', () => {
        const {container} = renderButton(makeController(), {enabled: false});
        expect(container).toBeEmptyDOMElement();
    });

    test('offers to start a huddle when none is running', () => {
        renderButton(makeController());
        expect(screen.getByRole('button', {name: 'Start huddle'})).toBeInTheDocument();
    });

    test('shows the participant count and joins on click', async () => {
        const controller = makeController();
        renderButton(controller, {withHuddle: true});
        await userEvent.click(screen.getByRole('button', {name: 'Join (2)'}));
        expect(controller.join).toHaveBeenCalledWith('c1');
    });
});
