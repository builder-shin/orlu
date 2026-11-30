// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {useIntl} from 'react-intl';

import messages from '@components/safety/messages';
import {useServerUrl} from '@context/server';
import {useTheme} from '@context/theme';
import {getHeaderOptions, useNavigationHeader} from '@hooks/navigation_header';
import {useUserBlocks} from '@hooks/user_blocks';
import BlockedUsers from '@screens/blocked_users';

export default function BlockedUsersRoute() {
    const intl = useIntl();
    const theme = useTheme();
    const serverUrl = useServerUrl();
    const state = useUserBlocks();
    useNavigationHeader({
        showWhenPushed: true,
        headerOptions: {headerTitle: intl.formatMessage(messages.blocked), ...getHeaderOptions(theme)},
    });
    return <BlockedUsers key={JSON.stringify([serverUrl, state.owner])}/>;
}
