// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {act} from '@testing-library/react-native';
import React, {type ComponentProps} from 'react';

import {fetchGroupMessageMembersCommonTeams} from '@actions/remote/channel';
import {renderWithIntl} from '@test/intl-test-helper';

import PostDraft from './post_draft';

jest.mock('@actions/remote/channel', () => ({
    fetchGroupMessageMembersCommonTeams: jest.fn(),
    switchToPenultimateChannel: jest.fn(),
}));
jest.mock('@components/autocomplete', () => jest.fn(() => null));
jest.mock('@hooks/autocomplete', () => ({useAutocompleteDefaultAnimatedValues: jest.fn(() => [0, 0])}));
jest.mock('@hooks/header', () => ({useDefaultHeaderHeight: jest.fn(() => 0)}));
jest.mock('./draft_handler', () => {
    const {Text} = require('react-native');
    const DraftHandler = () => <Text testID='draft_handler'>{'input'}</Text>;
    return DraftHandler;
});

describe('components/post_draft/PostDraft team DM', () => {
    const baseProps: ComponentProps<typeof PostDraft> = {
        testID: 'post_draft',
        canPost: true,
        channelId: 'dm-id',
        channelIsReadOnly: false,
        deactivatedChannel: false,
        channelTeamId: 'team1',
        containerHeight: 0,
        isChannelScreen: true,
        location: 'channel',
    };
    const fetchMock = jest.mocked(fetchGroupMessageMembersCommonTeams);

    beforeEach(() => {
        fetchMock.mockReset();
    });

    it('shows restricted notice when team not common', async () => {
        fetchMock.mockResolvedValue({teams: [{id: 'team2'} as Team]});
        const {findByTestId, queryByTestId} = renderWithIntl(<PostDraft {...baseProps}/>);

        expect(queryByTestId('draft_handler')).toBeTruthy(); // pending: input stays
        expect(await findByTestId('post_draft.restricted_dm')).toBeTruthy();
        expect(queryByTestId('draft_handler')).toBeNull();
        expect(fetchMock).toHaveBeenCalledWith(expect.anything(), 'dm-id');
    });

    it('shows input when team common', async () => {
        fetchMock.mockResolvedValue({teams: [{id: 'team1'} as Team]});
        const {queryByTestId} = renderWithIntl(<PostDraft {...baseProps}/>);
        await act(async () => {
            await Promise.resolve();
        });

        expect(fetchMock).toHaveBeenCalledTimes(1);
        expect(queryByTestId('post_draft.restricted_dm')).toBeNull();
        expect(queryByTestId('draft_handler')).toBeTruthy();
    });

    it('shows input when the request fails', async () => {
        fetchMock.mockResolvedValue({error: new Error('x')});
        const {queryByTestId} = renderWithIntl(<PostDraft {...baseProps}/>);
        await act(async () => {
            await Promise.resolve();
        });

        expect(queryByTestId('post_draft.restricted_dm')).toBeNull();
        expect(queryByTestId('draft_handler')).toBeTruthy();
    });

    it('makes no request for teamless channels', async () => {
        const {queryByTestId} = renderWithIntl(
            <PostDraft
                {...baseProps}
                channelTeamId=''
            />,
        );
        await act(async () => {
            await Promise.resolve();
        });

        expect(fetchMock).not.toHaveBeenCalled();
        expect(queryByTestId('post_draft.restricted_dm')).toBeNull();
    });
});
