// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import {defineMessages, useIntl} from 'react-intl';

import {Preferences} from '@orlu/redux/constants';
import {SYSTEM_THEME_TYPE, prefersDarkColorScheme} from '@orlu/redux/selectors/entities/preferences';
import type {Theme, ThemeKey} from '@orlu/redux/selectors/entities/preferences';
import {changeOpacity} from '@orlu/redux/utils/theme_utils';

import ThemeThumbnail from '../theme_thumbnail';

type Props = {
    theme: Theme;
    updateTheme: (theme: Theme) => void;
    allowedThemes: string[];
};

const messages = defineMessages({
    quartz: {id: 'user.settings.display.theme.light', defaultMessage: 'Light'},
    onyx: {id: 'user.settings.display.theme.dark', defaultMessage: 'Dark'},
    system: {id: 'user.settings.display.theme.system', defaultMessage: 'System'},
});

// svgId keeps the thumbnail's <title> id unique when the same theme is drawn twice.
const renderThumbnail = (themeKey: ThemeKey, svgId: string = themeKey) => {
    const theme = Preferences.THEMES[themeKey];
    return (
        <ThemeThumbnail
            themeKey={svgId}
            themeName={theme.type}
            sidebarBg={theme.sidebarBg}
            sidebarText={changeOpacity(theme.sidebarText, 0.48)}
            sidebarUnreadText={theme.sidebarUnreadText}
            onlineIndicator={theme.onlineIndicator}
            awayIndicator={theme.awayIndicator}
            dndIndicator={theme.dndIndicator}
            centerChannelColor={changeOpacity(theme.centerChannelColor, 0.16)}
            centerChannelBg={theme.centerChannelBg}
            newMessageSeparator={theme.newMessageSeparator}
            buttonBg={theme.buttonBg}
        />
    );
};

// Left half light, right half dark.
const systemThumbnail = (
    <div style={{display: 'flex', width: 112, height: 86}}>
        <div style={{width: 56, overflow: 'hidden'}}>{renderThumbnail('quartz', 'system-quartz')}</div>
        <div style={{width: 56, overflow: 'hidden', display: 'flex', justifyContent: 'flex-end'}}>{renderThumbnail('onyx', 'system-onyx')}</div>
    </div>
);

const PremadeThemeChooser = ({theme, updateTheme, allowedThemes = []}: Props) => {
    const {formatMessage} = useIntl();
    const isAllowed = (key: ThemeKey) => allowedThemes.length === 0 || allowedThemes.includes(key);

    const options: Array<{type: string; label: string; thumbnail: React.ReactNode; select: () => Theme}> = [];
    for (const key of ['quartz', 'onyx'] as ThemeKey[]) {
        if (isAllowed(key)) {
            options.push({
                type: Preferences.THEMES[key].type!,
                label: formatMessage(messages[key]),
                thumbnail: renderThumbnail(key),
                select: () => ({...Preferences.THEMES[key]}),
            });
        }
    }
    if (isAllowed('quartz') && isAllowed('onyx')) {
        options.push({
            type: SYSTEM_THEME_TYPE,
            label: formatMessage(messages.system),
            thumbnail: systemThumbnail,
            select: () => ({...Preferences.THEMES[prefersDarkColorScheme() ? 'onyx' : 'quartz'], type: SYSTEM_THEME_TYPE}),
        });
    }

    return (
        <div
            id='premadeThemesSection'
            className='row appearance-section'
            aria-labelledby='standardThemes'
        >
            <div className='clearfix'>
                {options.map((option) => (
                    <div
                        className='col-xs-6 col-sm-3 premade-themes'
                        key={'premade-theme-key' + option.type}
                    >
                        <button
                            id={`premadeTheme${option.type}`}
                            className={`premadeThemeButton ${option.type === theme.type ? 'active' : ''}`}
                            onClick={() => updateTheme(option.select())}
                        >
                            <label>
                                {option.thumbnail}
                                <div className='theme-label'>{option.label}</div>
                            </label>
                        </button>
                    </div>
                ))}
            </div>
        </div>
    );
};

export default PremadeThemeChooser;
