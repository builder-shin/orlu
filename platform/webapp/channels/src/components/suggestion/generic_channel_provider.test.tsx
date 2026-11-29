// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {renderWithContext} from 'tests/react_testing_utils';
import {TestHelper} from 'utils/test_helper';

import {GenericChannelSuggestion} from './generic_channel_provider';

describe('GenericChannelSuggestion', () => {
    const channel = TestHelper.getChannelMock({id: 'chan1', type: 'O', name: 'test', display_name: 'Test Channel'});
    const baseProps = {
        id: 'test-suggestion',
        item: channel,
        isSelection: false,
        term: 'test',
        matchedPretext: 'test',
        onClick: jest.fn(),
        onMouseMove: jest.fn(),
    };

    test('should render globe icon for open channel', () => {
        const {container} = renderWithContext(
            <GenericChannelSuggestion
                ref={null}
                {...baseProps}
            />,
        );

        const icon = container.querySelector('i');
        expect(icon).toHaveClass('icon', 'icon-globe');
    });
});
