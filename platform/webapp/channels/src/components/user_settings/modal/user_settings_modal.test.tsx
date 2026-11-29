// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {screen} from '@testing-library/react';
import type {ComponentProps} from 'react';
import React from 'react';

import type {DeepPartial} from '@mattermost/types/utilities';

import {renderWithContext, userEvent} from 'tests/react_testing_utils';
import {TestHelper} from 'utils/test_helper';

import type {GlobalState} from 'types/store';

import UserSettingsModal from './index';

type Props = ComponentProps<typeof UserSettingsModal>;

const baseProps: Props = {
    isContentProductSettings: true,
    onExited: jest.fn(),
};

const baseState: DeepPartial<GlobalState> = {
    entities: {
        users: {
            currentUserId: 'id',
            profiles: {
                id: TestHelper.getUserMock({id: 'id'}),
            },
        },
    },
};

jest.mock('@mattermost/client', () => ({
    ...jest.requireActual('@mattermost/client'),
    Client4: class MockClient4 extends jest.requireActual('@mattermost/client').Client4 {
        getUserCustomProfileAttributesValues = jest.fn();
    },
}));

jest.mock('utils/utils', () => ({
    getDisplayName: jest.fn(() => 'Test User'),
}));

describe('do first render to avoid other testing issues', () => {
    // For some reason, the first time we render, the modal does not
    // completly renders. This makes it so further tests go properly
    // through.
    renderWithContext(<UserSettingsModal {...baseProps}/>, baseState);
});

describe('collapsing the settings pane on mobile', () => {
    it('hides the settings pane and clears the active tab', async () => {
        renderWithContext(<UserSettingsModal {...baseProps}/>, baseState);

        const modalDialog = screen.getByRole('tab', {name: 'display'}).closest('.settings-modal');
        expect(modalDialog).toBeInTheDocument();
        expect(modalDialog).not.toHaveClass('display--content');

        // Selecting a tab shows the settings pane over the tab list on mobile
        await userEvent.click(screen.getByRole('tab', {name: 'display'}));

        expect(modalDialog).toHaveClass('display--content');
        expect(screen.getByRole('tab', {name: 'display'})).toHaveAttribute('aria-selected', 'true');

        // Pressing back collapses the settings pane to show the tab list again
        await userEvent.click(screen.getByRole('button', {name: 'Collapse Icon'}));

        expect(modalDialog).not.toHaveClass('display--content');
        expect(screen.getByRole('tab', {name: 'display'})).toHaveAttribute('aria-selected', 'false');
    });
});
