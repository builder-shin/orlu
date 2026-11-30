// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import keyMirror from '@orlu/redux/utils/key_mirror';

export default keyMirror({
    RECEIVED_PREFERENCES: null,
    SET_USER_BLOCK_SCOPE: null,
    INVALIDATE_USER_BLOCK_SNAPSHOT: null,
    RECEIVE_USER_BLOCK_SNAPSHOT: null,
    USER_BLOCK_SNAPSHOT_FAILED: null,
    RECEIVED_ALL_PREFERENCES: null,
    DELETED_PREFERENCES: null,
    RECEIVED_USER_PREFERENCES: null,
    RECEIVED_USER_ALL_PREFERENCES: null,
});
