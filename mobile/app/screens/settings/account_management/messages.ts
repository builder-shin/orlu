// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {defineMessages} from 'react-intl';

export default defineMessages({
    title: {id: 'account_management.title', defaultMessage: 'Account management'},
    leave: {id: 'account_management.leave', defaultMessage: 'Leave organization'},
    leaveScope: {id: 'account_management.leave_scope', defaultMessage: 'Conversations and attachments stay in {team}. Your account and your other organizations are kept. You may need a new invitation to return.'},
    leaveError: {id: 'account_management.leave_error', defaultMessage: 'Could not leave this organization. If you are the last administrator, assign another administrator and try again.'},
    erase: {id: 'account_management.erase', defaultMessage: 'Permanently delete account and my data'},
    scope: {id: 'account_management.scope', defaultMessage: 'Your account, messages, and attachments will be deleted from all organizations on this server. This includes your one-to-one conversations with shared bots, their replies, related notifications, and attachments. Other people’s replies and independent copies are kept. Shared integrations transfer to an administrator. Once deletion starts, it cannot be undone.'},
    password: {id: 'account_management.password', defaultMessage: 'Current password'},
    mfa: {id: 'account_management.mfa', defaultMessage: 'MFA code'},
    confirm: {id: 'account_management.confirm', defaultMessage: 'Confirm permanent deletion'},
    unavailable: {id: 'account_management.unavailable', defaultMessage: 'Account deletion is unavailable on this server.'},
    admin: {id: 'account_management.admin', defaultMessage: 'Assign another system administrator and remove your system administrator role before deleting your account.'},
    lastAdmin: {id: 'account_management.last_admin', defaultMessage: 'Assign another administrator in each organization where you are the last administrator.'},
    webhook: {id: 'account_management.webhook', defaultMessage: 'Disable active outgoing webhooks in Integrations before deleting your account.'},
    blocked: {id: 'account_management.blocked', defaultMessage: 'Deletion is unavailable for this account. Ask your server administrator to review account eligibility and shared resources.'},
    rejected: {id: 'account_management.rejected', defaultMessage: 'The server declined the request. Check your current password, MFA code, and account eligibility.'},
    cleanupPending: {id: 'account_management.cleanup_pending', defaultMessage: 'Account deletion was accepted. This device still has local data to clear.'},
    retryCleanup: {id: 'account_management.retry_cleanup', defaultMessage: 'Retry clearing this device'},
    sessionChanged: {id: 'account_management.session_changed', defaultMessage: 'Could not verify the selected server and account. Reopen Account Management on the intended server and try again.'},
    localError: {id: 'account_management.local_error', defaultMessage: 'Could not securely prepare or finish this request on this device. Try again.'},
    status: {id: 'account_management.status', defaultMessage: 'Account deletion status'},
    uncertain: {id: 'account_management.uncertain', defaultMessage: 'The server has not confirmed a result. Your receipt is saved on this device. Check again when connected.'},
    pending: {id: 'account_management.pending', defaultMessage: 'Deletion in progress'},
    retrying: {id: 'account_management.retrying', defaultMessage: 'Server is retrying deletion'},
    completed: {id: 'account_management.completed', defaultMessage: 'Deletion complete'},
    refresh: {id: 'account_management.refresh', defaultMessage: 'Check again'},
    signin: {id: 'account_management.signin', defaultMessage: 'Continue to sign in'},
    none: {id: 'account_management.no_receipt', defaultMessage: 'No deletion receipt is saved on this device.'},
    remove: {id: 'account_management.remove_receipt', defaultMessage: 'Remove this receipt from device'},
    removeScope: {id: 'account_management.remove_scope', defaultMessage: 'Without this receipt, this device cannot look up this deletion again.'},
    receiptLabel: {id: 'account_management.receipt_label', defaultMessage: '{server} · Requested {date}'},
});
