// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useCallback} from 'react';
import {StyleSheet, View} from 'react-native';

import AddMembersBox from '@components/channel_actions/add_members_box';
import CopyChannelLinkBox from '@components/channel_actions/copy_channel_link_box';
import FavoriteBox from '@components/channel_actions/favorite_box';
import MutedBox from '@components/channel_actions/mute_box';
import SetHeaderBox from '@components/channel_actions/set_header_box';
import {dismissBottomSheet} from '@screens/navigation';
import {isTypeDMorGM} from '@utils/channel';

type Props = {
    channelId: string;
    channelType?: ChannelType;
    inModal?: boolean;
    testID?: string;
    canManageMembers: boolean;
}

export const CHANNEL_ACTIONS_OPTIONS_HEIGHT = 62;

const styles = StyleSheet.create({
    wrapper: {
        flexDirection: 'row',
        height: CHANNEL_ACTIONS_OPTIONS_HEIGHT,
    },
    separator: {
        width: 8,
    },
});

const ChannelActions = ({
    channelId,
    channelType,
    inModal = false,
    canManageMembers,
    testID,
}: Props) => {
    const onCopyLinkAnimationEnd = useCallback(() => {
        if (!inModal) {
            requestAnimationFrame(async () => {
                await dismissBottomSheet();
            });
        }
    }, [inModal]);

    const isDMOrGM = isTypeDMorGM(channelType);

    return (
        <View style={styles.wrapper}>
            <FavoriteBox
                channelId={channelId}
                showSnackBar={!inModal}
                testID={testID}
            />
            <View style={styles.separator}/>
            <MutedBox
                channelId={channelId}
                showSnackBar={!inModal}
                testID={testID}
            />
            <View style={styles.separator}/>
            {isDMOrGM &&
                <SetHeaderBox
                    channelId={channelId}
                    inModal={inModal}
                    testID={`${testID}.set_header.action`}
                />
            }
            {canManageMembers &&
                <AddMembersBox
                    channelId={channelId}
                    inModal={inModal}
                    testID={`${testID}.add_members.action`}
                />
            }
            {!isDMOrGM &&
                <>
                    <View style={styles.separator}/>
                    <CopyChannelLinkBox
                        channelId={channelId}
                        onAnimationEnd={onCopyLinkAnimationEnd}
                        testID={`${testID}.copy_channel_link.action`}
                    />
                </>
            }
        </View>
    );
};

export default ChannelActions;
