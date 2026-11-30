// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {defaultIntl} from 'tests/helpers/intl-test-helper';

import {getErrorStringFromCode} from './utils';

test('identifies an unpublished scheduled post rejected by the safety filter', () => {
    expect(getErrorStringFromCode(defaultIntl, 'safety_blocked')).toMatch(/EDIT.*SJW@BEGINBUDDY.COM/);
});

test('distinguishes direct-message restrictions from a filter rejection', () => {
    expect(getErrorStringFromCode(defaultIntl, 'restricted_dm')).toMatch(/DIRECT MESSAGE/);
});
