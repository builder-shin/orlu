// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {lazy} from 'react';
import {connect} from 'react-redux';
import {bindActionCreators} from 'redux';
import type {Dispatch} from 'redux';

import {getUserPreferences} from '@orlu/redux/actions/preferences';
import {getUser, sendVerificationEmail} from '@orlu/redux/actions/users';
import {getConfig} from '@orlu/redux/selectors/entities/general';
import {getUserPreferences as getUserPreferencesSelector} from '@orlu/redux/selectors/entities/preferences';
import {supportsUserBlocks} from '@orlu/redux/selectors/entities/user_blocks';
import {getCurrentUser, getUser as getUserSelector} from '@orlu/redux/selectors/entities/users';

import {makeAsyncComponent} from 'components/async_load';

import type {GlobalState} from 'types/store';

const UserSettingsModalAsync = makeAsyncComponent('UserSettingsModal', lazy(() => import('./user_settings_modal')));

import type {OwnProps} from './user_settings_modal';

function mapStateToProps(state: GlobalState, ownProps: OwnProps) {
    const config = getConfig(state);

    const sendEmailNotifications = config.SendEmailNotifications === 'true';
    const requireEmailVerification = config.RequireEmailVerification === 'true';

    const user = ownProps.adminMode && ownProps.userID ? getUserSelector(state, ownProps.userID) : getCurrentUser(state);

    return {
        user,
        userPreferences: ownProps.adminMode && ownProps.userID ? getUserPreferencesSelector(state, ownProps.userID) : undefined,
        sendEmailNotifications,
        requireEmailVerification,
        showSafetySettings: !ownProps.adminMode && supportsUserBlocks(state),
    };
}

function mapDispatchToProps(dispatch: Dispatch) {
    return {
        actions: bindActionCreators({
            sendVerificationEmail,
            getUserPreferences,
            getUser,
        }, dispatch),
    };
}

export default connect(mapStateToProps, mapDispatchToProps)(UserSettingsModalAsync);
