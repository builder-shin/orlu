// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {useCallback, useLayoutEffect, useRef} from 'react';
import {useStore} from 'react-redux';

import type {GlobalState} from 'types/store';

export default function useModalRequestGuard(modalId: string) {
    const store = useStore<GlobalState>();
    const mounted = useRef(false);
    const request = useRef(0);

    useLayoutEffect(() => {
        mounted.current = true;
        return () => {
            mounted.current = false;
        };
    }, []);

    return useCallback(() => {
        const modal = store.getState().views.modals.modalState[modalId];
        const id = ++request.current;

        // Redux replaces the entry when the same dialog ID is reopened.
        return () => mounted.current && request.current === id && store.getState().views.modals.modalState[modalId] === modal;
    }, [modalId, store]);
}
