// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {defineMessage, defineMessages} from 'react-intl';

export const reasons = defineMessages({
    harassment: {id: 'safety.reason.harassment', defaultMessage: 'Harassment'},
    hate: {id: 'safety.reason.hate', defaultMessage: 'Hate'},
    sexual_exploitation: {id: 'safety.reason.sexual_exploitation', defaultMessage: 'Sexual exploitation'},
    illegal: {id: 'safety.reason.illegal', defaultMessage: 'Illegal content'},
    rights: {id: 'safety.reason.rights', defaultMessage: 'Rights infringement'},
    other: {id: 'safety.reason.other', defaultMessage: 'Other'},
});

export const statuses = defineMessages({
    pending: {id: 'safety.status.pending', defaultMessage: 'Received'},
    reviewing: {id: 'safety.status.reviewing', defaultMessage: 'Under review'},
    closed: {id: 'safety.status.closed', defaultMessage: 'Closed'},
});

export const outcomes = defineMessages({
    none: {id: 'safety.outcome.none', defaultMessage: 'Awaiting a decision'},
    no_action: {id: 'safety.outcome.no_action', defaultMessage: 'Closed without action'},
    content_hidden: {id: 'safety.outcome.content_hidden', defaultMessage: 'Message hidden'},
    account_suspended: {id: 'safety.outcome.account_suspended', defaultMessage: 'Account suspended'},
});

export const loadError = defineMessage({id: 'safety.load_error', defaultMessage: 'Unable to load this information. Try again.'});
export const blockSyncError = defineMessage({
    id: 'safety.block.sync_error',
    defaultMessage: 'Your change was saved. The blocked users list could not be refreshed. Try refreshing again.',
});
export const retryLabel = defineMessage({id: 'safety.retry', defaultMessage: 'Try again'});
export const reportLabel = defineMessage({id: 'safety.report', defaultMessage: 'Report message'});
export const blockLabel = defineMessage({id: 'safety.block', defaultMessage: 'Block user'});
export const unblockLabel = defineMessage({id: 'safety.unblock', defaultMessage: 'Unblock user'});
export const safetySettingsLabel = defineMessage({id: 'safety.settings', defaultMessage: 'Safety and reports'});
