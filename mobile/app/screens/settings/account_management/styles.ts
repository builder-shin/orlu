// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {makeStyleSheetFromTheme} from '@utils/theme';
import {typography} from '@utils/typography';

export const getStyles = makeStyleSheetFromTheme((theme: Theme) => ({
    section: {gap: 12, paddingVertical: 16},
    heading: {color: theme.centerChannelColor, ...typography('Heading', 400, 'SemiBold')},
    body: {color: theme.centerChannelColor, ...typography('Body', 200)},
    input: {color: theme.centerChannelColor, borderColor: theme.centerChannelColor, borderWidth: 1, borderRadius: 4, paddingHorizontal: 12, minHeight: 48},
}));
