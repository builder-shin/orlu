// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import {type Edge, SafeAreaView} from 'react-native-safe-area-context';

import FormattedText from '@components/formatted_text';
import {useTheme} from '@context/theme';
import {changeOpacity, makeStyleSheetFromTheme} from '@utils/theme';
import {typography} from '@utils/typography';

type Props = {
    testID?: string;
}

const getStyleSheet = makeStyleSheetFromTheme((theme) => ({
    wrapper: {
        paddingHorizontal: 20,
        paddingVertical: 10,
        borderTopWidth: 1,
        backgroundColor: theme.centerChannelBg,
        borderTopColor: changeOpacity(theme.centerChannelColor, 0.20),
    },
    text: {
        ...typography('Body', 200, 'Regular'),
        textAlign: 'center',
        color: theme.centerChannelColor,
    },
}));

const edges: Edge[] = ['bottom'];

export default function RestrictedDM({testID}: Props) {
    const theme = useTheme();
    const style = getStyleSheet(theme);

    return (
        <SafeAreaView
            edges={edges}
            testID={testID}
            style={style.wrapper}
        >
            <FormattedText
                id='mobile.post_draft.restricted_dm.left_team'
                defaultMessage='A member of this conversation has left this team. New messages cannot be posted.'
                style={style.text}
            />
        </SafeAreaView>
    );
}
