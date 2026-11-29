// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {screen} from '@testing-library/react';
import React from 'react';

import type {Channel} from '@mattermost/types/channels';

import {renderWithContext} from 'tests/react_testing_utils';

import ChannelIcon from './channel_icon';

function makeChannel(partial: Partial<Channel> = {}): Channel {
    return {
        id: 'channel-1',
        type: 'O',
        delete_at: 0,
        ...partial,
    } as Channel;
}

describe('components/ChannelIcon', () => {
    it('renders the default SVG icon on a non-archived channel', () => {
        renderWithContext(
            <ChannelIcon
                channel={makeChannel({type: 'O'})}
                data-testid='channel-icon'
            />,
        );
        const icon = screen.getByTestId('channel-icon');
        expect(icon).not.toHaveClass('svg-text-color');
    });

    it('does not add svg-text-color on an archived channel', () => {
        renderWithContext(
            <ChannelIcon
                channel={makeChannel({type: 'O', delete_at: 1234})}
                data-testid='channel-icon'
            />,
        );
        const icon = screen.getByTestId('channel-icon');
        expect(icon).not.toHaveClass('svg-text-color');
    });

    it('renders an SVG element when size prop is provided', () => {
        const {container} = renderWithContext(
            <ChannelIcon
                channel={makeChannel()}
                size={20}
            />,
        );
        expect(container.querySelector('svg')).toBeInTheDocument();
    });

    it('does not inject data-testid when the prop is omitted', () => {
        // Regression: ChannelIcon previously passed data-testid={undefined} unconditionally,
        // which overrides a downstream icon component's own hardcoded data-testid via JSX spread.
        const {container} = renderWithContext(
            <ChannelIcon channel={makeChannel({type: 'O'})}/>,
        );
        expect(container.querySelector('[data-testid]')).not.toBeInTheDocument();
    });
});
