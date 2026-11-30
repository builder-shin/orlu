// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {withDatabase, withObservables} from '@nozbe/watermelondb/react';
import React from 'react';

import {useServerUrl} from '@context/server';
import {observeCurrentUserId} from '@queries/servers/system';

import DeletionStatusScreen from '.';

import type {WithDatabaseArgs} from '@typings/database/database';

function AuthenticatedStatus({userId}: {userId: string}) {
    const serverUrl = useServerUrl();
    return (
        <DeletionStatusScreen
            key={userId}
            serverUrl={serverUrl}
            userId={userId}
        />
    );
}

export default withDatabase(withObservables([], ({database}: WithDatabaseArgs) => ({
    userId: observeCurrentUserId(database),
}))(AuthenticatedStatus));
