// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {PreferenceTypes} from '@orlu/redux/action_types';

import preferences from './preferences';

test.each([
    PreferenceTypes.RECEIVED_ALL_PREFERENCES,
    PreferenceTypes.RECEIVED_PREFERENCES,
])('keeps reserved block rows out of generic preference writes (%s)', (type) => {
    const theme = {user_id: 'current', category: 'theme', name: '', value: 'light'};
    const reserved = {user_id: 'current', category: 'blocked_user', name: 'other', value: 'true'};
    const state = preferences(undefined, {type, data: [theme, reserved]});
    expect(Object.values(state.myPreferences)).toEqual([theme]);
});
