// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {fireEvent} from '@testing-library/react-native';
import React from 'react';
import {Text} from 'react-native';

import {renderWithIntlAndTheme} from '@test/intl-test-helper';

import {PostVisibility} from './post_gate';

it('keeps content out of the accessibility tree until this post is revealed, and resets on invalidation', () => {
    const tree = (mode: 'checking' | 'blocked' | 'visible') => (
        <PostVisibility mode={mode}>
            <Text accessibilityLabel='original attachment'>{'original'}</Text>
        </PostVisibility>
    );
    const screen = renderWithIntlAndTheme(tree('blocked'));
    expect(screen.queryByLabelText('original attachment')).toBeNull();
    fireEvent.press(screen.getByText('Show this message'));
    expect(screen.getByLabelText('original attachment')).toBeTruthy();
    screen.rerender(tree('checking'));
    expect(screen.queryByLabelText('original attachment')).toBeNull();
    screen.rerender(tree('blocked'));
    expect(screen.queryByLabelText('original attachment')).toBeNull();
});
