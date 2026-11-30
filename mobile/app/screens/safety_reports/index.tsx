// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useCallback, useEffect, useRef, useState} from 'react';
import {useIntl} from 'react-intl';
import {Text, View} from 'react-native';

import {safetySession} from '@actions/remote/user_blocks';
import Button from '@components/button';
import FormattedText from '@components/formatted_text';
import messages from '@components/safety/messages';
import SettingContainer from '@components/settings/container';
import {useServerUrl} from '@context/server';
import {useTheme} from '@context/theme';
import {getCurrentUserId} from '@queries/servers/system';
import {getStyles} from '@screens/settings/account_management/styles';

import type {SafetyReport} from '@typings/api/safety';

function mergePage(previous: SafetyReport[], rows: SafetyReport[]) {
    return Array.from(new Map([...previous, ...rows].map((row) => [row.id, row])).values());
}

export default function SafetyReports({owner}: {owner: string}) {
    const serverUrl = useServerUrl();
    const theme = useTheme();
    const intl = useIntl();
    const styles = getStyles(theme);
    const [reports, setReports] = useState<SafetyReport[]>([]);
    const [page, setPage] = useState(0);
    const [more, setMore] = useState(false);
    const [status, setStatus] = useState<'loading' | 'ready' | 'error'>('loading');
    const request = useRef<symbol | undefined>(undefined);
    const load = useCallback(
        async (nextPage: number) => {
            const id = Symbol();
            request.current = id;
            setStatus('loading');
            try {
                const session = safetySession(serverUrl);
                if ((await getCurrentUserId(session.database)) !== owner || !session.current()) {
                    throw new Error('Account changed');
                }
                const rows = await session.client.getOwnSafetyReports(nextPage);
                if (request.current === id && session.current()) {
                    setReports((previous) => mergePage(nextPage ? previous : [], rows));
                    setPage(nextPage);
                    setMore(rows.length === 50);
                    setStatus('ready');
                }
            } catch {
                if (request.current === id) {
                    setStatus('error');
                }
            }
        },
        [owner, serverUrl],
    );
    useEffect(() => {
        load(0);
        return () => {
            // Invalidate every outstanding page when the owner or route changes.
            request.current = undefined;
        };
    }, [load]);
    const date = (at: number) => intl.formatDate(at) + ' ' + intl.formatTime(at);
    return (
        <SettingContainer testID='safety.reports'>
            <Button
                theme={theme}
                text={intl.formatMessage(messages.refresh)}
                disabled={status === 'loading'}
                onPress={() => load(0)}
            />
            {status === 'error' && <FormattedText
                {...messages.failed}
                style={styles.body}/>}
            {status === 'ready' && !reports.length && (
                <FormattedText
                    {...messages.none}
                    style={styles.body}
                />
            )}
            {reports.map((row) => (
                <View
                    key={row.id}
                    style={styles.section}
                >
                    <Text style={styles.heading}>
                        {intl.formatMessage(messages[row.reason])}
                        {' · '}
                        {intl.formatMessage(messages[row.status])}
                    </Text>
                    <FormattedText
                        {...messages.reportId}
                        values={{id: row.id}}
                        style={styles.body}
                    />
                    <FormattedText
                        {...messages.receivedAt}
                        values={{date: date(row.create_at)}}
                        style={styles.body}
                    />
                    {row.first_response_at > 0 ? (
                        <FormattedText
                            {...messages.firstAt}
                            values={{date: date(row.first_response_at)}}
                            style={styles.body}
                        />
                    ) : (
                        <FormattedText
                            {...messages.waiting}
                            style={styles.body}
                        />
                    )}
                    {row.closed_at > 0 && (
                        <FormattedText
                            {...messages.closedAt}
                            values={{date: date(row.closed_at)}}
                            style={styles.body}
                        />
                    )}
                    {row.outcome && row.outcome !== 'none' && (
                        <FormattedText
                            {...messages[row.outcome]}
                            style={styles.body}
                        />
                    )}
                    {Boolean(row.result) && <Text style={styles.body}>{row.result}</Text>}
                </View>
            ))}
            {more && (
                <Button
                    theme={theme}
                    text={intl.formatMessage(messages.more)}
                    disabled={status === 'loading'}
                    onPress={() => load(page + 1)}
                />
            )}
        </SettingContainer>
    );
}
