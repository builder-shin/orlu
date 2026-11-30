// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {useIntl} from 'react-intl';

import {useTheme} from '@context/theme';
import {getHeaderOptions, useNavigationHeader} from '@hooks/navigation_header';
import DeletionStatus from '@screens/deletion_status/authenticated';
import messages from '@screens/settings/account_management/messages';

export default function DeletionStatusRoute() {
    const intl = useIntl();
    const theme = useTheme();

    useNavigationHeader({
        showWhenPushed: true,
        headerOptions: {
            headerTitle: intl.formatMessage(messages.status),
            ...getHeaderOptions(theme),
        },
    });

    return (<DeletionStatus/>);
}
