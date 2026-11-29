// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {memo} from 'react';
import {FormattedMessage} from 'react-intl';

import NotificationSeparator from 'components/widgets/separator/notification-separator';

const NewMessageSeparator = () => {
    return (
        <div className='new-separator'>
            <NotificationSeparator>
                <FormattedMessage
                    id='posts_view.newMsg'
                    defaultMessage='New Messages'
                />
            </NotificationSeparator>
        </div>
    );
};

export default memo(NewMessageSeparator);
