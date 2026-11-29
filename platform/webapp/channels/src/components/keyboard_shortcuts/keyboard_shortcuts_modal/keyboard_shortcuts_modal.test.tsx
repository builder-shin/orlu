// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import KeyboardShortcutsModal from 'components/keyboard_shortcuts/keyboard_shortcuts_modal/keyboard_shortcuts_modal';

import {renderWithContext} from 'tests/react_testing_utils';

describe('components/KeyboardShortcutsModal', () => {
    const initialState = {
        entities: {
            general: {
                config: {},
            },
        },
    };

    test('should match snapshot modal', () => {
        const {baseElement} = renderWithContext(
            <KeyboardShortcutsModal onExited={jest.fn()}/>,
            initialState,
        );

        expect(baseElement).toMatchSnapshot();
    });
});
