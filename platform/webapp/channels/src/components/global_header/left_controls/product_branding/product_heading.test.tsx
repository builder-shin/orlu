// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {renderWithContext, screen} from 'tests/react_testing_utils';

import {ProductHeading} from './product_heading';

describe('ProductHeading', () => {
    test('should name Channels as a heading', () => {
        renderWithContext(<ProductHeading/>);

        expect(screen.getByRole('heading', {name: 'Channels'})).toBeInTheDocument();
    });
});
