// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useEffect, useRef, useState} from 'react';
import {useIntl} from 'react-intl';
import {Alert, TextInput, View} from 'react-native';

import {submitAccountDeletion} from '@actions/remote/account_deletion';
import Button from '@components/button';
import FormattedText from '@components/formatted_text';
import SettingContainer from '@components/settings/container';
import {Screens} from '@constants';
import {useServerUrl} from '@context/server';
import {useTheme} from '@context/theme';
import {usePreventDoubleTap} from '@hooks/utils';
import NetworkManager from '@managers/network_manager';
import {navigateToRoot, navigateToSettingsScreen} from '@screens/navigation';
import {confirmLeaveTeam} from '@utils/team_menu';

import messages from './messages';
import {getStyles} from './styles';

import type {DeletionEligibility} from '@client/rest/account_deletion';
import type TeamModel from '@typings/database/models/servers/team';

type Props = {team?: TeamModel; userId: string};

export default function AccountManagement({team, userId}: Props) {
    const intl = useIntl();
    const theme = useTheme();
    const styles = getStyles(theme);
    const serverUrl = useServerUrl();
    const [eligibility, setEligibility] = useState<DeletionEligibility>();
    const [mfaRequired, setMfaRequired] = useState(false);
    const [expanded, setExpanded] = useState(false);
    const [password, setPassword] = useState('');
    const [code, setCode] = useState('');
    const [message, setMessage] = useState<keyof typeof messages>();
    const [reload, setReload] = useState(0);
    const [busy, setBusy] = useState(false);
    const sending = useRef(false);

    useEffect(() => {
        let active = true;
        setEligibility(undefined);
        setExpanded(false);
        setPassword('');
        setCode('');
        setMessage(undefined);
        async function load() {
            try {
                const client = NetworkManager.getClient(serverUrl);
                const [result, user] = await Promise.all([client.getAccountDeletionEligibility(), client.getMe()]);
                if (active && user.id !== userId) {
                    setMessage('sessionChanged');
                } else if (active) {
                    setEligibility(result);
                    setMfaRequired(Boolean(user.mfa_active));
                }
            } catch {
                if (active) {
                    setMessage('unavailable');
                }
            }
        }
        load();
        return () => {
            active = false;
        };
    }, [serverUrl, userId, reload]);

    const submit = async () => {
        if (sending.current || !eligibility?.can_delete || !password || (mfaRequired && !code)) {
            return;
        }
        sending.current = true;
        setBusy(true);
        setPassword('');
        setCode('');
        try {
            const result = await submitAccountDeletion(serverUrl, userId, password, code);
            if (result === 'previousAccount') {
                setMessage('sessionChanged');
            } else if (result === 'uncertain' || result === 'rejected') {
                setMessage(result);
            }
        } catch {
            setMessage('localError');
        } finally {
            sending.current = false;
            setBusy(false);
        }
    };
    const leave = usePreventDoubleTap(() => {
        if (team) {
            confirmLeaveTeam(intl, serverUrl, team.id, team.displayName, {
                title: intl.formatMessage(messages.leave),
                body: intl.formatMessage(messages.leaveScope, {team: team.displayName}),
                onResult: (error) => {
                    if (error) {
                        setMessage('leaveError');
                    } else {
                        navigateToRoot();
                    }
                },
            });
        }
    });
    const confirm = usePreventDoubleTap(() => {
        Alert.alert(intl.formatMessage(messages.confirm), intl.formatMessage(messages.scope), [
            {text: intl.formatMessage({id: 'mobile.post.cancel', defaultMessage: 'Cancel'}), style: 'cancel'},
            {text: intl.formatMessage(messages.erase), style: 'destructive', onPress: submit},
        ]);
    });

    const blockers = eligibility?.blockers || [];
    let reason: keyof typeof messages = 'blocked';
    if (!eligibility?.enabled) {
        reason = 'unavailable';
    } else if (blockers.includes('system_admin')) {
        reason = 'admin';
    } else if (blockers.includes('last_team_admin')) {
        reason = 'lastAdmin';
    } else if (blockers.includes('outgoing_webhook')) {
        reason = 'webhook';
    }

    return (
        <SettingContainer testID='account_management'>
            {team && (
                <View style={styles.section}>
                    <FormattedText
                        {...messages.leave}
                        style={styles.heading}
                    />
                    <FormattedText
                        {...messages.leaveScope}
                        values={{team: team.displayName}}
                        style={styles.body}
                    />
                    <Button
                        theme={theme}
                        text={intl.formatMessage(messages.leave)}
                        emphasis='secondary'
                        onPress={leave}
                        testID='account_management.leave'
                    />
                </View>
            )}
            <View style={styles.section}>
                <FormattedText
                    {...messages.erase}
                    style={styles.heading}
                />
                <FormattedText
                    {...messages.scope}
                    style={styles.body}
                />
                {eligibility?.enabled && eligibility.can_delete ? (
                    <>
                        {expanded && (
                            <>
                                <FormattedText
                                    {...messages.password}
                                    style={styles.body}
                                />
                                <TextInput
                                    accessibilityLabel={intl.formatMessage(messages.password)}
                                    autoCapitalize='none'
                                    autoCorrect={false}
                                    secureTextEntry={true}
                                    style={styles.input}
                                    value={password}
                                    onChangeText={setPassword}
                                    testID='account_management.password'
                                />
                                {mfaRequired && (
                                    <>
                                        <FormattedText
                                            {...messages.mfa}
                                            style={styles.body}
                                        />
                                        <TextInput
                                            accessibilityLabel={intl.formatMessage(messages.mfa)}
                                            autoCapitalize='none'
                                            autoCorrect={false}
                                            keyboardType='number-pad'
                                            secureTextEntry={true}
                                            style={styles.input}
                                            value={code}
                                            onChangeText={setCode}
                                            testID='account_management.mfa'
                                        />
                                    </>
                                )}
                            </>
                        )}
                        <Button
                            theme={theme}
                            text={intl.formatMessage(expanded ? messages.confirm : messages.erase)}
                            isDestructive={true}
                            disabled={busy || (expanded && (!password || (mfaRequired && !code)))}
                            onPress={expanded ? confirm : () => setExpanded(true)}
                            testID='account_management.delete'
                        />
                    </>
                ) : Boolean(eligibility) && (
                    <FormattedText
                        {...messages[reason]}
                        style={styles.body}
                    />
                )}
                {message && (
                    <FormattedText
                        {...messages[message]}
                        style={styles.body}
                    />
                )}
                {message === 'unavailable' && (
                    <Button
                        theme={theme}
                        text={intl.formatMessage(messages.refresh)}
                        onPress={() => setReload(reload + 1)}
                    />
                )}
                <Button
                    theme={theme}
                    text={intl.formatMessage(messages.status)}
                    emphasis='tertiary'
                    onPress={() => navigateToSettingsScreen(Screens.DELETION_STATUS)}
                    testID='account_management.status'
                />
            </View>
        </SettingContainer>
    );
}
