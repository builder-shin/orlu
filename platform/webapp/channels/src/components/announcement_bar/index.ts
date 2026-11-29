// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {connect} from 'react-redux';
import {bindActionCreators} from 'redux';
import type {Dispatch} from 'redux';

import {getStandardAnalytics} from '@orlu/redux/actions/admin';
import {getCloudSubscription, getCloudCustomer} from '@orlu/redux/actions/cloud';
import {dismissError} from '@orlu/redux/actions/errors';
import {Permissions} from '@orlu/redux/constants';
import {getConfig, getLicense} from '@orlu/redux/selectors/entities/general';
import {haveISystemPermission} from '@orlu/redux/selectors/entities/roles';
import {isCurrentUserSystemAdmin} from '@orlu/redux/selectors/entities/users';
import {getDisplayableErrors} from '@orlu/redux/selectors/errors';

import {dismissNotice} from 'actions/views/notice';

import type {GlobalState} from 'types/store';

import AnnouncementBarController from './announcement_bar_controller';

function mapStateToProps(state: GlobalState) {
    const canViewSystemErrors = haveISystemPermission(state, {permission: Permissions.MANAGE_SYSTEM});
    const license = getLicense(state);
    const config = getConfig(state);
    const errors = getDisplayableErrors(state);
    const isCloud = license.Cloud === 'true';
    const subscription = state.entities.cloud?.subscription;
    const userIsAdmin = isCurrentUserSystemAdmin(state);

    let latestError = null;
    if (errors && errors.length >= 1) {
        latestError = errors[0];
    }

    return {
        license,
        config,
        canViewSystemErrors,
        latestError,
        isCloud,
        subscription,
        userIsAdmin,
    };
}

function mapDispatchToProps(dispatch: Dispatch) {
    const dismissFirstError = dismissError.bind(null, 0);
    return {
        actions: bindActionCreators({
            getStandardAnalytics,
            dismissError: dismissFirstError,
            dismissNotice,
            getCloudSubscription,
            getCloudCustomer,
        }, dispatch),
    };
}

export default connect(mapStateToProps, mapDispatchToProps)(AnnouncementBarController);
