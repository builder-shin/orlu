// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {screen} from '@testing-library/react';
import React from 'react';

import type {Channel} from '@mattermost/types/channels';

import {renderWithContext} from 'tests/react_testing_utils';

import ChannelTypeIcon from './channel_type_icon';

function makeChannel(partial: Partial<Channel> = {}): Channel {
    return {
        id: 'channel-1',
        type: 'O',
        delete_at: 0,
        ...partial,
    } as Channel;
}

describe('components/ChannelTypeIcon', () => {
    it('renders icon-globe for an open channel', () => {
        const {container} = renderWithContext(
            <ChannelTypeIcon channel={makeChannel({type: 'O'})}/>,
        );
        const el = container.querySelector('i');
        expect(el).toHaveClass('icon', 'icon-globe');
    });

    it('renders icon-lock-outline for a private channel', () => {
        const {container} = renderWithContext(
            <ChannelTypeIcon channel={makeChannel({type: 'P'})}/>,
        );
        const el = container.querySelector('i');
        expect(el).toHaveClass('icon', 'icon-lock-outline');
    });

    it('renders icon-archive-outline for an archived open channel', () => {
        const {container} = renderWithContext(
            <ChannelTypeIcon channel={makeChannel({type: 'O', delete_at: 1234})}/>,
        );
        const el = container.querySelector('i');
        expect(el).toHaveClass('icon', 'icon-archive-outline');
    });

    it('renders icon-archive-lock-outline for an archived private channel', () => {
        const {container} = renderWithContext(
            <ChannelTypeIcon channel={makeChannel({type: 'P', delete_at: 1234})}/>,
        );
        const el = container.querySelector('i');
        expect(el).toHaveClass('icon', 'icon-archive-lock-outline');
    });

    it('renders icon-globe when channel is missing', () => {
        const {container} = renderWithContext(
            <ChannelTypeIcon/>,
        );
        const el = container.querySelector('i');
        expect(el).toHaveClass('icon', 'icon-globe');
    });

    it('appends extra className prop', () => {
        const {container} = renderWithContext(
            <ChannelTypeIcon
                channel={makeChannel()}
                className='extra-class'
            />,
        );
        const el = container.querySelector('i');
        expect(el).toHaveClass('icon', 'icon-globe', 'extra-class');
    });

    it('passes through extra HTML attributes', () => {
        renderWithContext(
            <ChannelTypeIcon
                channel={makeChannel()}
                data-testid='channel-icon'
            />,
        );
        expect(screen.getByTestId('channel-icon')).toBeInTheDocument();
    });
});
