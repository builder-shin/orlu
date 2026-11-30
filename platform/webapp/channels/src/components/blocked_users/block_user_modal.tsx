// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useState} from 'react';
import {FormattedMessage, useIntl} from 'react-intl';
import {useDispatch} from 'react-redux';

import {GenericModal} from '@orlu/components';

import {refreshUserBlocks, updateUserBlock} from '@orlu/redux/actions/user_blocks';

import {blockLabel, blockSyncError, retryLabel} from 'components/safety_reports/messages';

export const BLOCK_USER_MODAL_ID = 'basic_safety_block_user';

export default function BlockUserModal({userId, onExited}: {userId: string; onExited: () => void}) {
    const dispatch = useDispatch();
    const {formatMessage} = useIntl();
    const [pending, setPending] = useState(false);
    const [error, setError] = useState(false);
    const [saved, setSaved] = useState(false);
    const title = formatMessage(blockLabel);

    async function block() {
        if (pending) {
            return;
        }
        setPending(true);
        setError(false);
        const result = saved ? await dispatch(refreshUserBlocks()) : await dispatch(updateUserBlock(userId, true));
        setPending(false);
        if (result.data && !result.error) {
            onExited();
        } else if (result.data) {
            setSaved(true);
        } else if (!saved) {
            setError(true);
        }
    }

    return (
        <GenericModal
            id='BlockUserModal'
            compassDesign={true}
            ariaLabel={title}
            modalHeaderText={title}
            confirmButtonText={saved ? formatMessage(retryLabel) : title}
            onExited={onExited}
            handleCancel={onExited}
            handleConfirm={block}
            autoCloseOnConfirmButton={false}
            isConfirmDisabled={pending}
        >
            <p>
                <FormattedMessage
                    id='safety.block.effects'
                    defaultMessage='New direct messages between you will be prevented. You will not receive notifications for their new messages, and their messages in shared conversations will be hidden until you choose to show them. Existing direct messages remain readable.'
                />
            </p>
            <p>
                <FormattedMessage
                    id='safety.block.manage'
                    defaultMessage='Manage blocked users in Safety and reports in your profile settings.'
                />
            </p>
            {saved && <p role='alert'><FormattedMessage {...blockSyncError}/></p>}
            {error && (
                <p role='alert'>
                    <FormattedMessage
                        id='safety.block.error'
                        defaultMessage='Could not block this user. Try again.'
                    />
                </p>
            )}
        </GenericModal>
    );
}
