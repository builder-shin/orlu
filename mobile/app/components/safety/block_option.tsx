// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useRef} from 'react';
import {useIntl} from 'react-intl';
import {Alert} from 'react-native';

import {changeUserBlock, safetySession} from '@actions/remote/user_blocks';
import OptionItem from '@components/option_item';
import {useServerUrl} from '@context/server';
import {useUserBlocks} from '@hooks/user_blocks';
import {usePreventDoubleTap} from '@hooks/utils';

import messages from './messages';

export default function BlockOption({
    target,
    label,
    unblock = false,
}: {
    target: string;
    label?: string;
    unblock?: boolean;
}) {
    const state = useUserBlocks();
    const serverUrl = useServerUrl();
    const {formatMessage} = useIntl();
    const busy = useRef(false);
    const removing = unblock || state.ids.includes(target);
    const action = removing ? messages.unblock : messages.block;
    const confirm = usePreventDoubleTap(() => {
        if (busy.current) {
            return;
        }
        const session = safetySession(serverUrl);
        Alert.alert(formatMessage(action), formatMessage(removing ? messages.unblockInfo : messages.blockInfo), [
            {text: formatMessage(messages.canceled), style: 'cancel'},
            {
                text: formatMessage(action),
                style: 'destructive',
                onPress: async () => {
                    if (busy.current || !session.current()) {
                        return;
                    }
                    busy.current = true;
                    try {
                        const ready = await changeUserBlock(serverUrl, state.owner, target, !removing);
                        if (!ready && session.current()) {
                            Alert.alert(formatMessage(messages.savedPending));
                        }
                    } catch {
                        if (session.current()) {
                            Alert.alert(formatMessage(messages.failed));
                        }
                    } finally {
                        busy.current = false;
                    }
                },
            },
        ]);
    });
    if (
        !state.owner ||
        !target ||
        target === state.owner ||
        (!removing && (!state.enabled || state.status !== 'ready'))
    ) {
        return null;
    }
    return (
        <OptionItem
            type='default'
            icon='account-minus-outline'
            label={label || formatMessage(action)}
            description={label ? formatMessage(action) : undefined}
            action={confirm}
            testID={removing ? 'safety.unblock' : 'safety.block'}
        />
    );
}
