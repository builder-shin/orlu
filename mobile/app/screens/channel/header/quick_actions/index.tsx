// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import {View} from 'react-native';

import ChannelActions from '@components/channel_actions';
import InfoBox from '@components/channel_actions/info_box';
import LeaveChannelLabel from '@components/channel_actions/leave_channel_label';
import {useTheme} from '@context/theme';
import {changeOpacity, makeStyleSheetFromTheme} from '@utils/theme';

export type ChannelQuickActionsProps = {
    channelId: string;
}

export const SEPARATOR_HEIGHT = 17;
export const MARGIN = 8;

const getStyleSheet = makeStyleSheetFromTheme((theme: Theme) => ({
    container: {
        flex: 1,
    },
    line: {
        backgroundColor: changeOpacity(theme.centerChannelColor, 0.08),
        height: 1,
        marginVertical: MARGIN,
    },
    wrapper: {
        marginBottom: MARGIN,
    },
    separator: {
        width: MARGIN,
    },
}));

const ChannelQuickActions = ({
    channelId,
}: ChannelQuickActionsProps) => {
    const theme = useTheme();
    const styles = getStyleSheet(theme);

    return (
        <View style={styles.container}>
            <View style={styles.wrapper}>
                <ChannelActions
                    channelId={channelId}
                    testID='channel.quick_actions'
                />
            </View>
            <InfoBox
                channelId={channelId}
                showAsLabel={true}
                testID='channel.quick_actions.channel_info.action'
            />
            <View style={styles.line}/>
            <LeaveChannelLabel
                channelId={channelId}
                testID='channel.quick_actions.leave_channel.action'
            />
        </View>
    );
};

export default ChannelQuickActions;
