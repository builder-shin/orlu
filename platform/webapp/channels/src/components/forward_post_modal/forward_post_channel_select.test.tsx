// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {renderWithContext, screen} from 'tests/react_testing_utils';
import {TestHelper} from 'utils/test_helper';

import {FormattedOption, makeSelectedChannelOption} from './forward_post_channel_select';

jest.mock('@mattermost/compass-icons/components', () => ({
    ChevronDownIcon: () => <svg data-testid='chevron-down-icon'/>,
    GlobeIcon: () => <svg data-testid='globe-icon'/>,
    LockOutlineIcon: () => <svg data-testid='lock-outline-icon'/>,
    MessageTextOutlineIcon: () => <svg data-testid='message-text-outline-icon'/>,
}));

jest.mock('utils/channel_utils', () => ({
    getArchiveIconComponent: jest.fn(() => () => <svg data-testid='archive-icon'/>),
}));

jest.mock('components/custom_status/custom_status_emoji', () => () => <span data-testid='custom-status-emoji'/>);
jest.mock('components/profile_picture', () => () => (
    <img
        data-testid='profile-picture'
        alt='profile'
    />
));
jest.mock('components/shared_channel_indicator', () => () => <span data-testid='shared-channel-indicator'/>);
jest.mock('components/suggestion/suggestion_results', () => ({flattenItems: jest.fn(() => [])}));
jest.mock('components/suggestion/switch_channel_provider', () => jest.fn());
jest.mock('components/widgets/tag/bot_tag', () => () => <span data-testid='bot-tag'/>);
jest.mock('components/widgets/tag/guest_tag', () => () => <span data-testid='guest-tag'/>);

// Minimal Redux state to satisfy selectors used in FormattedOption
function makeState() {
    const user = TestHelper.getUserMock({id: 'user-1'});
    return {
        entities: {
            users: {
                currentUserId: 'user-1',
                profiles: {[user.id]: user},
                statuses: {},
            },
            channels: {channels: {}, myMembers: {}},
            teams: {teams: {}, myMembers: {}},
            general: {config: {}},
            preferences: {myPreferences: {}},
        },
    } as any;
}

describe('forward_post_channel_select/FormattedOption', () => {
    it('renders globe icon for open channel', () => {
        const channel = TestHelper.getChannelMock({id: 'ch-1', type: 'O', delete_at: 0});
        const option = makeSelectedChannelOption(channel);

        renderWithContext(
            <FormattedOption
                {...option}
                className='option'
            />,
            makeState(),
        );

        expect(screen.getByTestId('globe-icon')).toBeInTheDocument();
    });

    it('renders archive icon for archived open channel', () => {
        const channel = TestHelper.getChannelMock({id: 'ch-1', type: 'O', delete_at: 1234});
        const option = makeSelectedChannelOption(channel);

        renderWithContext(
            <FormattedOption
                {...option}
                className='option'
            />,
            makeState(),
        );

        expect(screen.getByTestId('archive-icon')).toBeInTheDocument();
    });

    it('renders lock icon for private channel', () => {
        const channel = TestHelper.getChannelMock({id: 'ch-1', type: 'P', delete_at: 0});
        const option = makeSelectedChannelOption(channel);

        renderWithContext(
            <FormattedOption
                {...option}
                className='option'
            />,
            makeState(),
        );

        expect(screen.getByTestId('lock-outline-icon')).toBeInTheDocument();
    });

    it('renders the group indicator for GM channel', () => {
        const channel = TestHelper.getChannelMock({id: 'ch-1', type: 'G', delete_at: 0});
        const option = makeSelectedChannelOption(channel);

        const {container} = renderWithContext(
            <FormattedOption
                {...option}
                className='option'
            />,
            makeState(),
        );

        expect(container.querySelector('.status--group')).toBeInTheDocument();
    });

    it('renders the profile picture for DM channel', () => {
        const dmUser = TestHelper.getUserMock({id: 'dm-user-1'});
        const channel = {
            ...TestHelper.getChannelMock({id: 'ch-1', type: 'D', delete_at: 0}),
            userId: dmUser.id,
        } as any;
        const option = makeSelectedChannelOption(channel);

        renderWithContext(
            <FormattedOption
                {...option}
                className='option'
            />,
            {
                entities: {
                    users: {
                        currentUserId: 'user-1',
                        profiles: {
                            'user-1': TestHelper.getUserMock({id: 'user-1'}),
                            [dmUser.id]: dmUser,
                        },
                        statuses: {},
                    },
                    channels: {channels: {}, myMembers: {}},
                    teams: {teams: {}, myMembers: {}},
                    general: {config: {}},
                    preferences: {myPreferences: {}},
                },
            } as any,
        );

        expect(screen.getByTestId('profile-picture')).toBeInTheDocument();
    });
});
