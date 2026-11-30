// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import type {Post} from '@orlu/types/posts';

import {Client4} from '@orlu/redux/client';

import * as ChannelActions from 'actions/views/channel';
import {openModal} from 'actions/views/modals';

import ModalController from 'components/modal_controller';

import {act, renderWithContext, screen, userEvent} from 'tests/react_testing_utils';
import {ModalIdentifiers} from 'utils/constants';
import {TestHelper} from 'utils/test_helper';

import type {ChannelOption} from './forward_post_channel_select';

import ForwardPostModal from './index';

const mockDestination = TestHelper.getChannelMock({id: 'destination', type: 'D', team_id: 'team', display_name: 'Selected destination'});

jest.mock('./forward_post_channel_select', () => ({
    ...jest.requireActual('./forward_post_channel_select'),
    __esModule: true,
    default: ({onSelect, value}: {onSelect: (option: ChannelOption) => void; value?: ChannelOption}) => (
        <button onClick={() => onSelect({label: mockDestination.display_name, value: mockDestination.id, details: mockDestination})}>
            {value?.label || 'Select destination'}
        </button>
    ),
}));

test('retains the comment and destination after a forward is rejected by the server', async () => {
    const error = {server_error_id: 'app.user_block.direct_unavailable', message: 'This conversation is unavailable', status_code: 403};
    const publish = jest.spyOn(Client4, 'createPost').mockRejectedValue(error);
    const onExited = jest.fn();
    const team = TestHelper.getTeamMock({id: 'team'});
    const channel = TestHelper.getChannelMock({id: 'direct', type: 'D', team_id: team.id, display_name: 'Original conversation'});
    const user = TestHelper.getUserMock({id: 'sender'});
    const post = TestHelper.getPostMock({id: 'original', channel_id: channel.id, type: ''});

    try {
        renderWithContext(
            <ForwardPostModal
                post={post}
                onExited={onExited}
            />,
            {
                entities: {
                    general: {config: {EnableBasicSafety: 'false'}},
                    teams: {currentTeamId: team.id, teams: {[team.id]: team}},
                    channels: {channels: {[channel.id]: channel}},
                    users: {currentUserId: user.id, profiles: {[user.id]: user}},
                },
            },
        );

        const comment = screen.getByPlaceholderText('Add a comment (optional)');
        await userEvent.type(comment, 'Keep this comment');
        await userEvent.click(screen.getByRole('button', {name: 'Forward'}));
        expect(await screen.findByRole('alert')).toHaveTextContent(error.message);
        expect(comment).toHaveValue('Keep this comment');
        expect(screen.getByRole('heading', {name: 'Forward message'})).toBeVisible();
        expect(onExited).not.toHaveBeenCalled();
        expect(publish).toHaveBeenCalledWith(expect.objectContaining({channel_id: channel.id, message: expect.stringContaining('Keep this comment')}));
    } finally {
        publish.mockRestore();
    }
});

test('does not navigate or close a replacement forward modal when an earlier publication succeeds', async () => {
    const team = TestHelper.getTeamMock({id: 'team'});
    const channel = TestHelper.getChannelMock({id: 'original-open', type: 'O', team_id: team.id});
    const user = TestHelper.getUserMock({id: 'sender'});
    const post = TestHelper.getPostMock({id: 'original', channel_id: channel.id, type: ''});
    let acknowledge!: (post: Post) => void;
    const publish = jest.spyOn(Client4, 'createPost').mockReturnValue(new Promise((resolve) => {
        acknowledge = resolve;
    }));

    const navigate = jest.spyOn(ChannelActions, 'switchToChannel');
    try {
        const {store} = renderWithContext(<ModalController/>, {
            entities: {
                general: {config: {EnableBasicSafety: 'false'}},
                teams: {currentTeamId: team.id, teams: {[team.id]: team}},
                channels: {channels: {[channel.id]: channel, [mockDestination.id]: mockDestination}},
                users: {currentUserId: user.id, profiles: {[user.id]: user}},
            },
        });
        const open = () => store.dispatch(openModal({
            modalId: ModalIdentifiers.FORWARD_POST_MODAL,
            dialogType: ForwardPostModal,
            dialogProps: {post},
        }));

        act(open);
        await userEvent.click(screen.getByRole('button', {name: 'Select destination'}));
        await userEvent.type(screen.getByPlaceholderText('Add a comment (optional)'), 'First comment');
        await userEvent.click(screen.getByRole('button', {name: 'Forward'}));
        expect(publish).toHaveBeenCalledTimes(1);
        await userEvent.click(screen.getByRole('button', {name: 'Cancel'}));
        act(open);
        await userEvent.type(screen.getByPlaceholderText('Add a comment (optional)'), 'Replacement comment');

        await act(async () => acknowledge({...post, id: 'forwarded'}));
        expect(screen.getByPlaceholderText('Add a comment (optional)')).toHaveValue('Replacement comment');
        expect(navigate).not.toHaveBeenCalled();
    } finally {
        navigate.mockRestore();
        publish.mockRestore();
    }
});
