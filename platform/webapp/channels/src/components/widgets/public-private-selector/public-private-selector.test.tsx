// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {renderWithContext, screen, userEvent} from 'tests/react_testing_utils';

import PublicPrivateSelector from './public-private-selector';

describe('components/widgets/public-private-selector', () => {
    test('renders Public and Private buttons', () => {
        const onChange = jest.fn();
        renderWithContext(
            <PublicPrivateSelector
                selected='O'
                onChange={onChange}
            />,
        );

        expect(screen.getByText('Public')).toBeInTheDocument();
        expect(screen.getByText('Private')).toBeInTheDocument();
        expect(screen.queryAllByRole('button')).toHaveLength(2);
    });

    test('clicking Public button fires onChange with OPEN_CHANNEL value', async () => {
        const onChange = jest.fn();
        renderWithContext(
            <PublicPrivateSelector
                selected='P'
                onChange={onChange}
            />,
        );

        const publicButton = screen.getByText('Public');
        await userEvent.click(publicButton);

        expect(onChange).toHaveBeenCalledWith('O');
    });
});
