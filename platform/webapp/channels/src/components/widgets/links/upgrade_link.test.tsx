// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {renderWithContext} from 'tests/react_testing_utils';

import UpgradeLink from './upgrade_link';

describe('components/widgets/links/UpgradeLink', () => {
    test('should match the snapshot on show', () => {
        const {container} = renderWithContext(<UpgradeLink/>);

        expect(container).toMatchSnapshot();
    });
});
