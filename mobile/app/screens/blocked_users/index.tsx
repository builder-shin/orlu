// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useEffect, useState} from 'react';
import {useIntl} from 'react-intl';

import {fetchMissingProfilesByIds} from '@actions/remote/user';
import {refreshUserBlocks} from '@actions/remote/user_blocks';
import Button from '@components/button';
import FormattedText from '@components/formatted_text';
import BlockOption from '@components/safety/block_option';
import messages from '@components/safety/messages';
import SettingContainer from '@components/settings/container';
import {useServerUrl} from '@context/server';
import {useTheme} from '@context/theme';
import DatabaseManager from '@database/manager';
import {useUserBlocks} from '@hooks/user_blocks';
import {queryUsersById} from '@queries/servers/user';

export default function BlockedUsers() {
    const serverUrl = useServerUrl();
    const state = useUserBlocks();
    const theme = useTheme();
    const intl = useIntl();
    const [names, setNames] = useState(new Map<string, string>());
    useEffect(() => {
        const db = DatabaseManager.serverDatabases[serverUrl]?.database;
        if (!db || !state.ids.length) {
            return undefined;
        }
        const sub = queryUsersById(db, state.ids).
            observeWithColumns(['username']).
            subscribe((users) => {
                const found = new Map<string, string>();
                for (const user of users) {
                    found.set(user.id, user.username);
                }
                setNames(found);
            });
        fetchMissingProfilesByIds(serverUrl, state.ids);
        return () => sub.unsubscribe();
    }, [serverUrl, state.ids]);
    useEffect(() => {
        refreshUserBlocks(serverUrl);
    }, [serverUrl]);
    return (
        <SettingContainer testID='safety.blocked'>
            <Button
                theme={theme}
                text={intl.formatMessage(messages.refresh)}
                disabled={state.status === 'loading'}
                onPress={() => refreshUserBlocks(serverUrl)}
            />
            {state.status === 'error' && <FormattedText {...messages.syncFailed}/>}
            {state.status === 'ready' && !state.ids.length && <FormattedText {...messages.noBlocks}/>}
            {state.ids.map((id) => (
                <BlockOption
                    key={id}
                    target={id}
                    unblock={true}
                    label={names.get(id) || intl.formatMessage(messages.unknownUser, {id})}
                />
            ))}
        </SettingContainer>
    );
}
