// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useEffect, useState} from 'react';
import {FormattedMessage} from 'react-intl';
import {useDispatch, useSelector} from 'react-redux';

import {Button} from '@orlu/compass-ui/components/button';
import type {GlobalState} from '@orlu/types/store';

import {refreshUserBlocks, updateUserBlock} from '@orlu/redux/actions/user_blocks';
import {getProfilesByIds} from '@orlu/redux/actions/users';
import {getBlockedUserIds, getUserBlockSnapshotStatus, isBasicSafetyEnabled} from '@orlu/redux/selectors/entities/user_blocks';
import {getCurrentUserId} from '@orlu/redux/selectors/entities/users';

import {blockSyncError, loadError, retryLabel, safetySettingsLabel, unblockLabel} from 'components/safety_reports/messages';
import {ReportList} from 'components/safety_reports/safety_reports';

import {getDisplayName} from 'utils/utils';

function BlockedUsers() {
    const dispatch = useDispatch();
    const ids = useSelector(getBlockedUserIds);
    const profiles = useSelector((state: GlobalState) => state.entities.users.profiles);
    const status = useSelector(getUserBlockSnapshotStatus);
    const [pending, setPending] = useState('');
    const [error, setError] = useState(false);
    const [savedWithoutRefresh, setSavedWithoutRefresh] = useState(false);

    useEffect(() => {
        dispatch(refreshUserBlocks());
    }, [dispatch]);

    useEffect(() => {
        if (ids.length > 0) {
            dispatch(getProfilesByIds([...ids]));
        }
    }, [dispatch, ids]);

    async function unblock(userId: string) {
        if (pending) {
            return;
        }
        setPending(userId);
        setError(false);
        const result = await dispatch(updateUserBlock(userId, false));
        setPending('');
        setError(!result.data);
        setSavedWithoutRefresh(Boolean(result.data && result.error));
    }

    return (
        <>
            <h3>
                <FormattedMessage
                    id='safety.block.list'
                    defaultMessage='Blocked users'
                />
            </h3>
            {status === 'loading' && (
                <p role='status'>
                    <FormattedMessage
                        id='safety.loading'
                        defaultMessage='Loading…'
                    />
                </p>
            )}
            {status === 'error' && (
                <>
                    <p role='alert'><FormattedMessage {...(savedWithoutRefresh ? blockSyncError : loadError)}/></p>
                    <Button onClick={() => dispatch(refreshUserBlocks())}><FormattedMessage {...retryLabel}/></Button>
                </>
            )}
            {status === 'ready' && ids.length === 0 && (
                <p>
                    <FormattedMessage
                        id='safety.block.empty'
                        defaultMessage='You have no blocked users.'
                    />
                </p>
            )}
            {error && (
                <p role='alert'>
                    <FormattedMessage
                        id='safety.unblock.error'
                        defaultMessage='Could not unblock this user. Try again.'
                    />
                </p>
            )}
            {ids.length > 0 && (
                <ul>
                    {ids.map((id) => {
                        const user = profiles[id];
                        const name = user ? getDisplayName(user) : id;
                        return (
                            <li
                                key={id}
                                className='SafetyReports__blocked-user'
                            >
                                <span>{name}</span>
                                <Button
                                    size='small'
                                    emphasis='secondary'
                                    loading={pending === id}
                                    disabled={Boolean(pending) || status !== 'ready'}
                                    onClick={() => unblock(id)}
                                >
                                    <FormattedMessage {...unblockLabel}/>
                                </Button>
                            </li>
                        );
                    })}
                </ul>
            )}
        </>
    );
}

export default function SafetySettings({collapseModal}: {collapseModal: () => void}) {
    const enabled = useSelector(isBasicSafetyEnabled);
    const userId = useSelector(getCurrentUserId);

    return (
        <section className='section-min section-max'>
            <div className='modal-header'>
                <Button
                    emphasis='tertiary'
                    onClick={collapseModal}
                    className='visible-xs'
                >
                    <FormattedMessage
                        id='safety.settings.back'
                        defaultMessage='Back'
                    />
                </Button>
                <h3><FormattedMessage {...safetySettingsLabel}/></h3>
            </div>
            <BlockedUsers key={userId}/>
            {enabled && (
                <>
                    <h3>
                        <FormattedMessage
                            id='safety.reports.own_title'
                            defaultMessage='My reports'
                        />
                    </h3>
                    <ReportList key={userId}/>
                </>
            )}
        </section>
    );
}
