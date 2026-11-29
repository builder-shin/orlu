// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {connect} from 'react-redux';

import type {Channel} from '@orlu/types/channels';

import {getDirectTeammate} from '@orlu/redux/selectors/entities/channels';
import {getCurrentUserId} from '@orlu/redux/selectors/entities/users';

import type {GlobalState} from 'types/store';

import SearchChannelSuggestion from './search_channel_suggestion';

type OwnProps = {
    item: Channel;
};

const mapStateToProps = (state: GlobalState, ownProps: OwnProps) => {
    const teammate = getDirectTeammate(state, ownProps.item.id);

    return {
        teammateIsBot: Boolean(teammate && teammate.is_bot),
        currentUserId: getCurrentUserId(state),
    };
};

export default connect(mapStateToProps, null, null, {forwardRef: true})(SearchChannelSuggestion);
