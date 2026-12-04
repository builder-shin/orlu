// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {nativeApplicationVersion, nativeBuildVersion} from 'expo-application';
import React, {useCallback, useState} from 'react';
import {defineMessages, useIntl} from 'react-intl';
import {Alert} from 'react-native';

import SettingItem from '@components/settings/item';
import {usePreventDoubleTap} from '@hooks/utils';
import {fetchApkUpdate, installApkUpdate, type ApkUpdate} from '@utils/apk_update';
import {getFullErrorMessage} from '@utils/errors';
import {logDebug, logError} from '@utils/log';

const messages = defineMessages({
    checking: {id: 'settings.app_update.checking', defaultMessage: 'Checking...'},
    downloading: {id: 'settings.app_update.downloading', defaultMessage: 'Downloading...'},
    upToDateTitle: {id: 'settings.app_update.up_to_date.title', defaultMessage: 'You\'re up to date'},
    upToDateBody: {id: 'settings.app_update.up_to_date.body', defaultMessage: 'Version {version} (build {build}) is the latest version.'},
    availableTitle: {id: 'settings.app_update.available.title', defaultMessage: 'Update available'},
    availableBody: {id: 'settings.app_update.available.body', defaultMessage: 'Version {version} (build {build}) is available. Do you want to update now?'},
    update: {id: 'settings.app_update.update', defaultMessage: 'Update'},
    cancel: {id: 'mobile.post.cancel', defaultMessage: 'Cancel'},
    failedTitle: {id: 'settings.app_update.failed.title', defaultMessage: 'Update failed'},
    checkFailed: {id: 'settings.app_update.check_failed', defaultMessage: 'Couldn\'t check for updates. Check your network connection and try again.'},
    downloadFailed: {id: 'settings.app_update.download_failed', defaultMessage: 'Couldn\'t download the update. Check your network connection and try again.'},
});

type Status = 'idle' | 'checking' | 'downloading';

const AppUpdate = () => {
    const intl = useIntl();
    const [status, setStatus] = useState<Status>('idle');

    const install = useCallback(async (update: ApkUpdate) => {
        setStatus('downloading');
        try {
            await installApkUpdate(update);
        } catch (error) {
            logError('error on AppUpdate.install', getFullErrorMessage(error));
            Alert.alert(intl.formatMessage(messages.failedTitle), intl.formatMessage(messages.downloadFailed));
        } finally {
            setStatus('idle');
        }
    }, [intl]);

    const check = useCallback(async () => {
        if (status !== 'idle') {
            logDebug('AppUpdate.check skipped while', status);
            return;
        }

        setStatus('checking');
        let update: ApkUpdate | undefined;
        try {
            update = await fetchApkUpdate();
        } catch (error) {
            logError('error on AppUpdate.check', getFullErrorMessage(error));
            Alert.alert(intl.formatMessage(messages.failedTitle), intl.formatMessage(messages.checkFailed));
            return;
        } finally {
            setStatus('idle');
        }

        if (!update) {
            Alert.alert(
                intl.formatMessage(messages.upToDateTitle),
                intl.formatMessage(messages.upToDateBody, {version: nativeApplicationVersion, build: nativeBuildVersion}),
            );
            return;
        }

        const available = update;
        Alert.alert(
            intl.formatMessage(messages.availableTitle),
            intl.formatMessage(messages.availableBody, {version: available.versionName, build: available.versionCode}),
            [
                {text: intl.formatMessage(messages.cancel), style: 'cancel'},
                {text: intl.formatMessage(messages.update), onPress: () => install(available)},
            ],
        );
    }, [install, intl, status]);

    const onPress = usePreventDoubleTap(check);

    const info = status === 'idle' ? `${nativeApplicationVersion} (${nativeBuildVersion})` : intl.formatMessage(status === 'checking' ? messages.checking : messages.downloading);

    return (
        <SettingItem
            info={info}
            onPress={onPress}
            optionName='app_update'
            testID='settings.app_update.option'
        />
    );
};

export default AppUpdate;
