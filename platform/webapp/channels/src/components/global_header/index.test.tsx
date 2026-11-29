// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {screen} from '@testing-library/react';
import React from 'react';

import {renderWithContext} from 'tests/react_testing_utils';
import {TestHelper} from 'utils/test_helper';

import GlobalHeader from './index';

// The controls are mocked so these tests stay focused on the header shell.
jest.mock('./left_controls/left_controls', () => () => (
    <div id='mock-left-controls'/>
));
jest.mock('./center_controls/center_controls', () => () => (
    <div id='mock-center-controls'/>
));
jest.mock('./right_controls/right_controls', () => () => (
    <div id='mock-right-controls'/>
));

describe('components/global/GlobalHeader', () => {
    const initialState = {
        entities: {
            general: {
                config: {},
                license: {
                    IsLicensed: 'false',
                },
            },
            preferences: {
                myPreferences: {},
            },
        },
    };

    const user = TestHelper.getUserMock();

    const loggedInState = {
        ...initialState,
        entities: {
            ...initialState.entities,
            users: {
                currentUserId: user.id,
                profiles: {
                    [user.id]: user,
                },
            },
        },
    };

    afterEach(() => {
        jest.clearAllMocks();
    });

    test('should not render when user is not logged in', () => {
        const state = {
            ...initialState,
            entities: {
                ...initialState.entities,
                users: {
                    currentUserId: '',
                },
            },
        };

        renderWithContext(<GlobalHeader/>, state);

        expect(screen.queryByRole('banner')).not.toBeInTheDocument();
    });

    test('should not render in mobile view', () => {
        const state = {
            ...loggedInState,
            views: {
                browser: {
                    windowSize: 'mobileView',
                },
            },
        };

        renderWithContext(<GlobalHeader/>, state);

        expect(screen.queryByRole('banner')).not.toBeInTheDocument();
    });

    test('should render as a banner landmark when user is logged in and not in mobile view', () => {
        renderWithContext(<GlobalHeader/>, loggedInState);

        expect(screen.getByRole('banner')).toBeInTheDocument();
    });
});
