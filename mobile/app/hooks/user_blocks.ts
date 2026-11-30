// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {useCallback, useEffect, useSyncExternalStore} from 'react';

import {getLoginGeneration} from '@actions/local/session/transition';
import {initialBlocks, refreshUserBlocks, userBlockState} from '@actions/remote/user_blocks';
import {useServerUrl} from '@context/server';
import DatabaseManager from '@database/manager';

export function useUserBlocks() {
    const serverUrl = useServerUrl();
    const db = DatabaseManager.serverDatabases[serverUrl]?.database;
    const state = db && userBlockState(db);
    useEffect(() => {
        if (state?.value === initialBlocks) {
            refreshUserBlocks(serverUrl);
        }
    }, [serverUrl, state]);
    const subscribe = useCallback((notify: () => void) => {
        const sub = state?.subscribe(notify);
        return () => sub?.unsubscribe();
    }, [state]);
    const snapshot = useCallback(() => {
        const value = state?.value;
        return value && value.generation === getLoginGeneration(serverUrl) ? value : initialBlocks;
    }, [serverUrl, state]);
    return useSyncExternalStore(subscribe, snapshot);
}
