// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useCallback} from 'react';
import {useIntl} from 'react-intl';
import {StyleSheet, TouchableOpacity, View} from 'react-native';

import {removePost} from '@actions/local/post';
import {retryFailedPost} from '@actions/remote/post';
import CompassIcon from '@components/compass_icon';
import SlideUpPanelItem, {ITEM_HEIGHT} from '@components/slide_up_panel_item';
import {MESSAGE_TYPE, SNACK_BAR_TYPE} from '@constants/snack_bar';
import {useServerUrl} from '@context/server';
import {bottomSheet, dismissBottomSheet} from '@screens/navigation';
import EditOption from '@screens/post_options/options/edit_option';
import {getSafetyErrorMessage} from '@utils/errors';
import {bottomSheetSnapPoint} from '@utils/helpers';
import {showSnackBar} from '@utils/snack_bar';

import type PostModel from '@typings/database/models/servers/post';

type FailedProps = {
    post: PostModel;
    theme: Theme;
}

const styles = StyleSheet.create({
    bottomSheet: {
        flex: 1,
    },
    retry: {
        justifyContent: 'center',
        marginLeft: 10,
    },
});

const Failed = ({post, theme}: FailedProps) => {
    const intl = useIntl();
    const serverUrl = useServerUrl();

    const onPress = useCallback(() => {
        const renderContent = () => {
            return (
                <View
                    testID='at_mention.bottom_sheet'
                    style={styles.bottomSheet}
                >
                    <SlideUpPanelItem
                        leftIcon='send-outline'
                        onPress={async () => {
                            await dismissBottomSheet();
                            const {error} = await retryFailedPost(serverUrl, post);
                            const policy = getSafetyErrorMessage(error);
                            if (policy) {
                                showSnackBar({barType: SNACK_BAR_TYPE.CREATE_POST_ERROR, customMessage: intl.formatMessage(policy), type: MESSAGE_TYPE.ERROR});
                            }
                        }}
                        testID='post.failed.retry'
                        text={intl.formatMessage({id: 'mobile.post.failed_retry', defaultMessage: 'Try Again'})}
                    />
                    <EditOption
                        post={post}
                        canDelete={false}
                    />
                    <SlideUpPanelItem
                        destructive={true}
                        leftIcon='close-circle-outline'
                        onPress={() => {
                            dismissBottomSheet();
                            removePost(serverUrl, post);
                        }}
                        testID='post.failed.delete'
                        text={intl.formatMessage({id: 'mobile.post.failed_delete', defaultMessage: 'Delete Message'})}
                    />
                </View>
            );
        };

        bottomSheet(renderContent, [1, bottomSheetSnapPoint(3, ITEM_HEIGHT)]);
    }, [intl, post, serverUrl]);

    return (
        <TouchableOpacity
            onPress={onPress}
            style={styles.retry}
            testID='post.failed.button'
        >
            <CompassIcon
                name='information-outline'
                size={26}
                color={theme.errorTextColor}
            />
        </TouchableOpacity>
    );
};

export default Failed;
