// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {renderWithContext, screen} from 'tests/react_testing_utils';

import ExternalLink from '.';

describe('components/external_link', () => {
    it('should render external link with correct attributes and the href unchanged', () => {
        renderWithContext(
            <ExternalLink href='https://example.com/page?a=1#section'>
                {'Click Me'}
            </ExternalLink>,
        );

        const linkElement = screen.getByRole('link', {name: 'Click Me'});

        expect(linkElement).toHaveAttribute('target', '_blank');
        expect(linkElement).toHaveAttribute('rel', 'noopener noreferrer');
        expect(linkElement).toHaveAttribute('href', 'https://example.com/page?a=1#section');
    });

    it('should be able to override target, rel', () => {
        renderWithContext(
            <ExternalLink
                target='test'
                rel='test'
                href='https://example.com'
            >{'Click Me'}</ExternalLink>,
        );

        expect(screen.getByText('Click Me')).toHaveAttribute('target', 'test');
        expect(screen.getByText('Click Me')).toHaveAttribute('rel', 'test');
    });
});
