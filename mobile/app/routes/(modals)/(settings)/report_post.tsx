// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {useIntl} from 'react-intl';

import messages from '@components/safety/messages';
import {useServerUrl} from '@context/server';
import {useTheme} from '@context/theme';
import {getHeaderOptions, useNavigationHeader} from '@hooks/navigation_header';
import {usePropsFromParams} from '@hooks/props_from_params';
import {useUserBlocks} from '@hooks/user_blocks';
import ReportPost from '@screens/report_post';

export default function ReportPostRoute() {
    const intl = useIntl();
    const theme = useTheme();
    const serverUrl = useServerUrl();
    const state = useUserBlocks();
    const params = usePropsFromParams<{postId: string; owner: string; serverUrl: string}>();
    useNavigationHeader({
        showWhenPushed: true,
        headerOptions: {headerTitle: intl.formatMessage(messages.report), ...getHeaderOptions(theme)},
    });
    return state.enabled && state.owner && params.owner === state.owner && params.serverUrl === serverUrl ? (
        <ReportPost
            key={JSON.stringify([serverUrl, state.owner, params.postId])}
            owner={state.owner}
            postId={params.postId}
        />
    ) : null;
}
