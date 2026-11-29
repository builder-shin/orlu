// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import type {Channel} from '@mattermost/types/channels';
import type {Team} from '@mattermost/types/teams';

import {renderWithContext, screen, userEvent} from 'tests/react_testing_utils';

import SearchableSyncJobChannelList from './searchable_sync_job_channel_list';

describe('SearchableSyncJobChannelList', () => {
    const team: Team = {
        id: 'team1',
        display_name: 'Team One',
    } as Team;

    const openChannel: Channel = {
        id: 'channel1',
        name: 'open-channel',
        display_name: 'Open Channel',
        type: 'O',
        delete_at: 0,
        team_id: 'team1',
        purpose: '',
    } as Channel;

    const baseProps = {
        channels: [openChannel],
        teams: {team1: team},
        channelsPerPage: 10,
        nextPage: jest.fn(),
        isSearch: false,
        search: jest.fn(),
        noResultsText: <>{'No results'}</>,
        loading: false,
        syncResults: {},
    };

    const baseState = {
        entities: {
            users: {currentUserId: 'user1'},
            general: {config: {}},
        },
    };

    describe('empty state', () => {
        const noResultsText = <span>{'No channels match your search or filter.'}</span>;

        const emptyProps = {
            ...baseProps,
            channels: [],
            noResultsText,
        };

        it('shows a neutral "no changes" message when there are no channels and no search term', () => {
            renderWithContext(
                <SearchableSyncJobChannelList {...emptyProps}/>,
                baseState,
            );

            expect(screen.getByText('No channels were affected by this job.')).toBeInTheDocument();
            expect(screen.getByText('0 Results')).toBeInTheDocument();
            expect(screen.getByLabelText('No channels were affected by this job.')).toBeInTheDocument();
            expect(screen.queryByText('No channels match your search or filter.')).not.toBeInTheDocument();
            expect(screen.queryByText(/No results for/)).not.toBeInTheDocument();
        });

        it('shows the search empty state when a search term yields no matches', async () => {
            renderWithContext(
                <SearchableSyncJobChannelList {...emptyProps}/>,
                baseState,
            );

            await userEvent.type(screen.getByPlaceholderText('Search channels'), 'nomatch');

            expect(screen.getByText('No results for "nomatch"')).toBeInTheDocument();
            expect(screen.getByLabelText('No results for "nomatch"')).toBeInTheDocument();
            expect(screen.getByText('No channels match your search or filter.')).toBeInTheDocument();
            expect(screen.queryByText('No channels were affected by this job.')).not.toBeInTheDocument();
        });

        it('reverts to the neutral message when the search term is cleared', async () => {
            renderWithContext(
                <SearchableSyncJobChannelList {...emptyProps}/>,
                baseState,
            );

            await userEvent.type(screen.getByPlaceholderText('Search channels'), 'nomatch');
            expect(screen.getByText('No results for "nomatch"')).toBeInTheDocument();

            await userEvent.click(screen.getByTestId('input-clear'));

            expect(screen.getByText('No channels were affected by this job.')).toBeInTheDocument();
            expect(screen.queryByText('No channels match your search or filter.')).not.toBeInTheDocument();
            expect(screen.queryByText(/No results for/)).not.toBeInTheDocument();
        });
    });
});
