// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {withDatabase, withObservables} from '@nozbe/watermelondb/react';

import {observeCurrentUserId} from '@queries/servers/system';
import {observeCurrentTeam} from '@queries/servers/team';

import AccountManagement from './account_management';

import type {WithDatabaseArgs} from '@typings/database/database';

export default withDatabase(withObservables(['database'], ({database}: WithDatabaseArgs) => ({
    team: observeCurrentTeam(database),
    userId: observeCurrentUserId(database),
}))(AccountManagement));
