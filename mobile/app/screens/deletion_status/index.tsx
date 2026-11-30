// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {router} from 'expo-router';
import React, {useCallback, useEffect, useRef, useState} from 'react';
import {useIntl} from 'react-intl';
import {Alert, AppState, View} from 'react-native';
import {SafeAreaView} from 'react-native-safe-area-context';

import {finishRecoveredDeletion} from '@actions/remote/account_deletion';
import {getAnonymousDeletionStatus, type DeletionStatus} from '@client/rest/account_deletion';
import Button from '@components/button';
import FormattedText from '@components/formatted_text';
import SettingContainer from '@components/settings/container';
import {Screens} from '@constants';
import {useTheme} from '@context/theme';
import {getActiveDeletionReceipts, removeDeletionReceipt, saveReceiptExpiry, type DeletionReceipt} from '@init/deletion_receipts';
import {navigateToSettingsScreen} from '@screens/navigation';
import messages from '@screens/settings/account_management/messages';
import {getStyles} from '@screens/settings/account_management/styles';

type Props = {serverUrl?: string; userId?: string};

function StatusRow({record, onRemove, authenticated}: {record: DeletionReceipt; onRemove: () => void; authenticated: boolean}) {
    const intl = useIntl();
    const theme = useTheme();
    const styles = getStyles(theme);
    const [status, setStatus] = useState<DeletionStatus['status'] | 'uncertain'>(record.expiresAt ? 'completed' : 'uncertain');
    const [busy, setBusy] = useState(false);
    const loading = useRef(false);
    const [cleanupPending, setCleanupPending] = useState(record.cleanup === 'pending');
    const [storageError, setStorageError] = useState(false);
    const check = useCallback(async () => {
        if (loading.current) {
            return;
        }
        loading.current = true;
        setBusy(true);
        let confirmed = false;
        try {
            const result = await getAnonymousDeletionStatus(record.serverUrl, record.receipt);
            confirmed = true;
            setStatus(result.status);
            try {
                if (result.expires_at) {
                    await saveReceiptExpiry(record.receipt, result.expires_at);
                }

            } catch {
                setStorageError(true);
            }
        } catch {
            setStatus(record.expiresAt ? 'completed' : 'uncertain');
        } finally {
            if (record.cleanup !== 'done' && (record.cleanup === 'pending' || confirmed) && (record.tokenHash || record.cleanup || authenticated)) {
                try {
                    const finished = await finishRecoveredDeletion(record, authenticated);
                    setCleanupPending(finished !== true);
                } catch {
                    setCleanupPending(true);
                }
            }
            loading.current = false;
            setBusy(false);
        }
    }, [record, authenticated]);
    useEffect(() => {
        check();
        const listener = AppState.addEventListener('change', (state) => {
            if (state === 'active') {
                check();
            }
        });
        return () => listener.remove();
    }, [check]);

    const remove = () => Alert.alert(intl.formatMessage(messages.remove), intl.formatMessage(messages.removeScope), [
        {text: intl.formatMessage({id: 'mobile.post.cancel', defaultMessage: 'Cancel'}), style: 'cancel'},
        {text: intl.formatMessage(messages.remove),
            style: 'destructive',
            onPress: async () => {
                try {
                    await removeDeletionReceipt(record.receipt);
                    onRemove();
                } catch {
                    setStorageError(true);
                }
            }},
    ]);
    return (
        <View style={styles.section}>
            <FormattedText
                {...messages.receiptLabel}
                values={{server: record.serverUrl, date: intl.formatDate(record.requestedAt, {month: 'short', day: 'numeric', hour: 'numeric', minute: 'numeric'})}}
                style={styles.body}
            />
            <FormattedText
                {...messages[status === 'processing' ? 'pending' : status]}
                style={styles.heading}
            />
            {cleanupPending && (
                <FormattedText
                    {...messages.cleanupPending}
                    style={styles.body}
                />
            )}
            {storageError && (
                <FormattedText
                    {...messages.localError}
                    style={styles.body}
                />
            )}
            <Button
                theme={theme}
                text={intl.formatMessage(cleanupPending ? messages.retryCleanup : messages.refresh)}
                disabled={busy}
                onPress={check}
                testID='deletion_status.refresh'
            />
            {status === 'completed' && !cleanupPending && (
                <Button
                    theme={theme}
                    text={intl.formatMessage(messages.remove)}
                    emphasis='tertiary'
                    onPress={remove}
                />
            )}
        </View>
    );
}

export default function DeletionStatusScreen({serverUrl, userId}: Props) {
    const intl = useIntl();
    const theme = useTheme();
    const styles = getStyles(theme);
    const [records, setRecords] = useState<DeletionReceipt[]>();
    const [error, setError] = useState(false);
    const [reload, setReload] = useState(0);
    useEffect(() => {
        let active = true;
        const belongsToAccount = (r: DeletionReceipt) => r.userId === userId && r.serverUrl === serverUrl;
        getActiveDeletionReceipts().then((all) => {
            if (active) {
                setRecords(serverUrl ? all.filter(belongsToAccount) : all);
                setError(false);
            }
        }).catch(() => {
            if (active) {
                setError(true);
            }
        });
        return () => {
            active = false;
        };
    }, [reload, serverUrl, userId]);
    return (
        <SafeAreaView style={{flex: 1, backgroundColor: theme.centerChannelBg}}>
            <SettingContainer testID='deletion_status'>
                <View style={styles.section}>
                    {!serverUrl && (
                        <FormattedText
                            {...messages.status}
                            style={styles.heading}
                        />
                    )}
                    {error && (
                        <FormattedText
                            {...messages.localError}
                            style={styles.body}
                        />
                    )}
                    {error && (
                        <Button
                            theme={theme}
                            text={intl.formatMessage(messages.refresh)}
                            onPress={() => setReload(reload + 1)}
                        />
                    )}
                    {records?.length === 0 && (
                        <FormattedText
                            {...messages.none}
                            style={styles.body}
                        />
                    )}
                    {records?.map((record) => (
                        <StatusRow
                            key={record.serverUrl + record.userId}
                            authenticated={Boolean(serverUrl && userId)}
                            record={record}
                            onRemove={() => setReload((n) => n + 1)}
                        />
                    ))}
                    {serverUrl && (
                        <Button
                            theme={theme}
                            text={intl.formatMessage(messages.title)}
                            emphasis='tertiary'
                            onPress={() => navigateToSettingsScreen(Screens.ACCOUNT_MANAGEMENT)}
                        />
                    )}
                    {!serverUrl && (
                        <Button
                            theme={theme}
                            text={intl.formatMessage(messages.signin)}
                            emphasis='tertiary'
                            onPress={() => router.replace('/(unauthenticated)/server')}
                            testID='deletion_status.signin'
                        />
                    )}
                </View>
            </SettingContainer>
        </SafeAreaView>
    );
}
