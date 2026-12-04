// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {act, fireEvent} from '@testing-library/react-native';
import React from 'react';
import {Alert, type AlertButton} from 'react-native';

import {renderWithIntl} from '@test/intl-test-helper';
import {fetchApkUpdate, installApkUpdate} from '@utils/apk_update';

import AppUpdate from './index';

jest.mock('@utils/apk_update');

const update = {versionCode: 842, versionName: '2.47.0', url: 'https://updates.beginbuddy.com/android/orlu-2.47.0-842.apk'};

const pressUpdateOption = async () => {
    const {getByTestId} = renderWithIntl(<AppUpdate/>);
    await act(async () => {
        fireEvent.press(getByTestId('settings.app_update.option'));
    });
};

describe('screens/settings/app_update', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        jest.spyOn(Alert, 'alert');
    });

    it('should ask before installing and install only after the user confirms', async () => {
        jest.mocked(fetchApkUpdate).mockResolvedValue(update);

        await pressUpdateOption();

        expect(Alert.alert).toHaveBeenCalledTimes(1);
        const [title, , buttons] = jest.mocked(Alert.alert).mock.calls[0];
        expect(title).toBe('Update available');
        expect(installApkUpdate).not.toHaveBeenCalled();

        await act(async () => {
            (buttons as AlertButton[])[1].onPress?.();
        });

        expect(installApkUpdate).toHaveBeenCalledWith(update);
    });

    it('should tell the user when the app is already up to date', async () => {
        jest.mocked(fetchApkUpdate).mockResolvedValue(undefined);

        await pressUpdateOption();

        expect(Alert.alert).toHaveBeenCalledWith('You\'re up to date', 'Version 0.0.0 (build 0) is the latest version.');
        expect(installApkUpdate).not.toHaveBeenCalled();
    });

    it('should show an error when the update check fails', async () => {
        jest.mocked(fetchApkUpdate).mockRejectedValue(new Error('offline'));

        await pressUpdateOption();

        expect(Alert.alert).toHaveBeenCalledWith('Update failed', 'Couldn\'t check for updates. Check your network connection and try again.');
    });
});
