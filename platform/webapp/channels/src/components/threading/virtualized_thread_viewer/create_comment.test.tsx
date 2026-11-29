// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import type {Channel} from '@mattermost/types/channels';
import type {DeepPartial} from '@mattermost/types/utilities';

import {renderWithContext, screen} from 'tests/react_testing_utils';
import {TestHelper} from 'utils/test_helper';

import type {GlobalState} from 'types/store';

import CreateComment from './create_comment';

jest.mock('components/advanced_create_comment', () => () => <div data-testid='advanced-create-comment'/>);

function makeState(channel: Channel, threadId: string): DeepPartial<GlobalState> {
    const post = TestHelper.getPostMock({id: threadId, channel_id: channel.id});
    return {
        entities: {
            channels: {
                channels: {[channel.id]: channel},
                myMembers: {},
                roles: {},
            },
            posts: {
                posts: {[post.id]: post},
                postsInChannel: {},
                postsInThread: {},
                reactions: {},
                openGraph: {},
                selectedPostId: '',
                currentFocusedPostId: '',
                messagesHistory: {messages: [], index: {}},
            },
            general: {config: {}},
            preferences: {myPreferences: {}},
            users: {currentUserId: 'user1', profiles: {}},
        },
        views: {
            threads: {
                selectedThreadIdInTeam: {},
            },
        },
    } as any;
}

describe('components/threading/CreateComment', () => {
    const threadId = 'thread-1';
    it('renders archived warning for archived channel', () => {
        const channel = TestHelper.getChannelMock({
            id: 'ch-1',
            type: 'O',
            delete_at: 1234,
        });

        renderWithContext(
            <CreateComment threadId={threadId}/>,
            makeState(channel, threadId),
        );

        expect(screen.getByText(/archived channel/i)).toBeInTheDocument();
    });

    it('renders SVG archive icon for archived channel', () => {
        const channel = TestHelper.getChannelMock({
            id: 'ch-1',
            type: 'O',
            delete_at: 1234,
        });

        const {container} = renderWithContext(
            <CreateComment threadId={threadId}/>,
            makeState(channel, threadId),
        );

        expect(container.querySelector('.channel-archived-warning__content svg')).toBeInTheDocument();
    });

    it('renders create comment form for non-archived channel', () => {
        const channel = TestHelper.getChannelMock({
            id: 'ch-1',
            type: 'O',
            delete_at: 0,
        });

        renderWithContext(
            <CreateComment threadId={threadId}/>,
            makeState(channel, threadId),
        );

        expect(screen.getByTestId('advanced-create-comment')).toBeInTheDocument();
    });
});
