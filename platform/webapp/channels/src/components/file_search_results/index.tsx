// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import {connect, useSelector} from 'react-redux';
import type {ConnectedProps} from 'react-redux';
import {bindActionCreators} from 'redux';
import type {Dispatch} from 'redux';

import type {FileInfo} from '@orlu/types/files';

import {getChannel} from '@orlu/redux/selectors/entities/channels';
import {getPost} from '@orlu/redux/selectors/entities/posts';

import {openModal} from 'actions/views/modals';

import useBlockedPost from 'components/blocked_post/blocked_post';

import type {GlobalState} from 'types/store';

import FileSearchResultItem from './file_search_result_item';

export type OwnProps = {
    channelId: string;
    fileInfo: FileInfo;
    teamName: string;
};

function mapStateToProps(state: GlobalState, ownProps: OwnProps) {
    const channel = getChannel(state, ownProps.channelId);

    return {
        channelDisplayName: '',
        channelType: channel?.type,
    };
}

function mapDispatchToProps(dispatch: Dispatch) {
    return {
        actions: bindActionCreators({
            openModal,
        }, dispatch),
    };
}

const connector = connect(mapStateToProps, mapDispatchToProps);

export type PropsFromRedux = ConnectedProps<typeof connector>;

function ProtectedFileSearchResult(props: OwnProps & PropsFromRedux) {
    const {fileInfo, channelId, channelType} = props;
    const postAuthorId = useSelector((state: GlobalState) => (fileInfo.post_id ? getPost(state, fileInfo.post_id)?.user_id : undefined));
    const protection = useBlockedPost({id: fileInfo.post_id || fileInfo.id, user_id: postAuthorId || fileInfo.user_id, channel_id: channelId}, channelType);
    if (protection.concealed) {
        return <li>{protection.placeholder}</li>;
    }
    return <FileSearchResultItem {...props}/>;
}

export default connector(ProtectedFileSearchResult);
