// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useEffect, useRef, useState} from 'react';
import {useIntl} from 'react-intl';
import {TextInput, View} from 'react-native';

import {safetySession} from '@actions/remote/user_blocks';
import Button from '@components/button';
import FormattedText from '@components/formatted_text';
import OptionItem from '@components/option_item';
import messages from '@components/safety/messages';
import SettingContainer from '@components/settings/container';
import {useServerUrl} from '@context/server';
import {useTheme} from '@context/theme';
import {usePreventDoubleTap} from '@hooks/utils';
import {getCurrentUserId} from '@queries/servers/system';
import {getStyles} from '@screens/settings/account_management/styles';
import {isErrorWithStatusCode} from '@utils/errors';

import type {SafetyReport, SafetyReportReason} from '@typings/api/safety';

const reasons: SafetyReportReason[] = ['harassment', 'hate', 'sexual_exploitation', 'illegal', 'rights', 'other'];

export default function ReportPost({postId, owner}: {postId: string; owner: string}) {
    const serverUrl = useServerUrl();
    const theme = useTheme();
    const {formatMessage, formatDate, formatTime} = useIntl();
    const [receipt, setReceipt] = useState<Pick<SafetyReport, 'id' | 'create_at'>>();
    const styles = getStyles(theme);
    const [reason, setReason] = useState<SafetyReportReason>();
    const [comment, setComment] = useState('');
    const [status, setStatus] = useState<'idle' | 'pending' | 'sent' | 'failed' | 'tooFrequent'>('idle');
    const busy = useRef(false);
    const mounted = useRef(true);
    useEffect(() => {
        mounted.current = true;
        return () => {
            mounted.current = false;
        };
    }, []);
    const submit = usePreventDoubleTap(async () => {
        if (!reason || busy.current || status === 'sent') {
            return;
        }
        busy.current = true;
        setStatus('pending');
        try {
            const session = safetySession(serverUrl);
            if (!session.current() || (await getCurrentUserId(session.database)) !== owner || !session.current()) {
                throw new Error('Account changed');
            }
            const report = await session.client.createSafetyReport({
                post_id: postId,
                reason,
                comment: comment.trim() || undefined,
            });
            if (!report.id || !(report.create_at > 0)) {
                throw new Error('Missing report ID');
            }
            if (mounted.current && session.current()) {
                setReceipt({id: report.id, create_at: report.create_at});
                setStatus('sent');
            }
        } catch (error) {
            if (mounted.current) {
                setStatus(isErrorWithStatusCode(error) && error.status_code === 429 ? 'tooFrequent' : 'failed');
            }
        } finally {
            busy.current = false;
        }
    });
    return (
        <SettingContainer testID='safety.report'>
            <View style={styles.section}>
                {status === 'sent' && receipt ? (
                    <>
                        <FormattedText
                            {...messages.sent}
                            style={styles.body}
                        />
                        <FormattedText
                            {...messages.reportId}
                            values={{id: receipt.id}}
                            style={styles.body}
                        />
                        <FormattedText
                            {...messages.receivedAt}
                            values={{date: formatDate(receipt.create_at) + ' ' + formatTime(receipt.create_at)}}
                            style={styles.body}
                        />
                    </>
                ) : (
                    <>
                        <FormattedText
                            {...messages.notice}
                            style={styles.body}
                        />
                        {reasons.map((value) => (
                            <OptionItem
                                key={value}
                                testID={`safety.reason.${value}`}
                                type='radio'
                                selected={reason === value}
                                disabled={status === 'pending'}
                                label={formatMessage(messages[value])}
                                action={() => setReason(value)}
                            />
                        ))}
                        <TextInput
                            multiline={true}
                            testID='safety.comment'
                            style={styles.input}
                            editable={status !== 'pending'}
                            accessibilityLabel={formatMessage(messages.comment)}
                            placeholder={formatMessage(messages.comment)}
                            value={comment}
                            onChangeText={(text) => setComment(Array.from(text).slice(0, 2000).join(''))}
                        />
                        {(status === 'failed' || status === 'tooFrequent') && (
                            <FormattedText
                                {...messages[status]}
                                style={styles.body}
                            />
                        )}
                        <Button
                            theme={theme}
                            testID='safety.submit'
                            disabled={!reason || status === 'pending'}
                            text={formatMessage(messages.submit)}
                            onPress={submit}
                        />
                    </>
                )}
            </View>
        </SettingContainer>
    );
}
