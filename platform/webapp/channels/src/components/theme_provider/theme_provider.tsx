// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useEffect, useMemo, useState} from 'react';
import {useSelector} from 'react-redux';

import {Preferences} from '@orlu/redux/constants';
import {getTheme} from '@orlu/redux/selectors/entities/preferences';

import {applyTheme} from 'utils/utils';

import type {GlobalState} from 'types/store';

import {ThemeContext} from './theme_context';

export default function ThemeProvider({children}: {children: React.ReactNode}) {
    // This keeps track of if we're in a themed part of the app. Realistically, it should only ever be 0 (unthemed) or
    // 1 (themed), but using a counter lets us handle cases where the start/stop functions are called multiple times or
    // in the wrong order.
    const [usingUserTheme, setUsingUserTheme] = useState(0);

    // Re-render on OS light/dark changes so a 'System' theme is re-resolved by getTheme.
    // shortcut: only this provider re-renders; components reading theme colors in JS refresh on the next store update.
    const [, setColorSchemeVersion] = useState(0);
    useEffect(() => {
        const query = window.matchMedia?.('(prefers-color-scheme: dark)');
        const handleChange = () => setColorSchemeVersion((version) => version + 1);
        query?.addEventListener?.('change', handleChange);
        return () => query?.removeEventListener?.('change', handleChange);
    }, []);

    const theme = useSelector((state: GlobalState) => {
        if (usingUserTheme > 0) {
            return getTheme(state);
        }

        return Preferences.THEMES.quartz;
    });

    useEffect(() => {
        applyTheme(theme);
    }, [theme]);

    const context = useMemo(() => ({
        startUsingUserTheme: () => setUsingUserTheme((count) => count + 1),
        stopUsingUserTheme: () => setUsingUserTheme((count) => count - 1),
    }), []);

    return (
        <ThemeContext.Provider value={context}>
            {children}
        </ThemeContext.Provider>
    );
}
