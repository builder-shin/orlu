// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {type ComponentProps} from 'react';

import DatabaseManager from '@database/manager';
import {renderWithEverything} from '@test/intl-test-helper';

import MyAutotranslation from './my_autotranslation';

import ChannelInfoOptions from './';

import type {Database} from '@nozbe/watermelondb';

const serverUrl = 'some.server.url';

jest.mock('./my_autotranslation');
jest.mocked(MyAutotranslation).mockImplementation((props: ComponentProps<typeof MyAutotranslation>) => {
    return React.createElement('MyAutotranslation', {...props, testID: 'my-autotranslation-option'});
});

describe('ChannelInfoOptions', () => {
    let database: Database;

    function getBaseProps(): ComponentProps<typeof ChannelInfoOptions> {
        return {
            channelId: 'channel-id',
            canManageMembers: false,
            isCRTEnabled: false,
            hasChannelSettingsActions: false,
            isAutotranslationEnabledForThisChannel: true,
            channelDisplayName: 'Channel 1',
        };
    }
    beforeEach(async () => {
        await DatabaseManager.init([serverUrl]);
        const serverDatabaseAndOperator = DatabaseManager.getServerDatabaseAndOperator(serverUrl);
        database = serverDatabaseAndOperator.database;
    });
    it('should not show my autotranslation option when isAutotranslationEnabledForThisChannel is false', () => {
        const props = getBaseProps();
        props.isAutotranslationEnabledForThisChannel = false;
        const {queryByTestId} = renderWithEverything(<ChannelInfoOptions {...props}/>, {database});
        expect(queryByTestId('my-autotranslation-option')).toBeNull();
    });
    it('should show my autotranslation option when isAutotranslationEnabledForThisChannel is true', () => {
        const props = getBaseProps();
        props.isAutotranslationEnabledForThisChannel = true;
        const {getByTestId} = renderWithEverything(<ChannelInfoOptions {...props}/>, {database});
        expect(getByTestId('my-autotranslation-option')).toBeTruthy();
    });
});
