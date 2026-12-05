// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React, {useCallback, useMemo} from 'react';
import {defineMessages, useIntl} from 'react-intl';
import {Text, TouchableOpacity, useWindowDimensions, View} from 'react-native';

import CompassIcon from '@components/compass_icon';
import {Preferences} from '@constants';
import {getDefaultThemeByAppearance, useTheme} from '@context/theme';
import {useIsTablet} from '@hooks/device';
import {changeOpacity, makeStyleSheetFromTheme} from '@utils/theme';
import {typography} from '@utils/typography';

import ThemeThumbnail from './theme_thumbnail';

const TILE_PADDING = 16;

export const SYSTEM_THEME_KEY = 'system';

// Labels for the theme types a user can pick, also shown as the current value in Display settings.
export const THEME_LABELS = defineMessages({
    Quartz: {id: 'settings_display.theme.light', defaultMessage: 'Light'},
    Onyx: {id: 'settings_display.theme.dark', defaultMessage: 'Dark'},
    System: {id: 'settings_display.theme.system', defaultMessage: 'System'},
});

const getStyleSheet = makeStyleSheetFromTheme((theme) => {
    return {
        container: {
            flexDirection: 'column',
            gap: 8,
        },
        imageWrapper: {
            position: 'relative',
            alignItems: 'flex-start',
        },
        thumbnail: {
            resizeMode: 'stretch',
        },
        splitThumbnail: {
            flexDirection: 'row',
        },
        thumbnailHalf: {
            overflow: 'hidden',
        },
        check: {
            position: 'absolute',
            right: 5,
            bottom: 5,
            color: theme.sidebarTextActiveBorder,
        },
        label: {
            color: theme.centerChannelColor,
            ...typography('Body', 200),
            textTransform: 'capitalize',
        },
        tilesContainer: {
            marginBottom: 30,
            flexDirection: 'row',
            flexWrap: 'wrap',
            backgroundColor: theme.centerChannelBg,
            gap: TILE_PADDING,
        },
    };
});

type ThemeTileProps = {
    action: (v: string) => void;
    actionValue: string;
    activeTheme: Theme;
    label: React.ReactElement;
    selected: boolean;
    testID?: string;
    theme: Theme;

    // Drawn on the right half, next to the left half of theme.
    secondTheme?: Theme;
};
export const ThemeTile = ({
    action,
    actionValue,
    activeTheme,
    label,
    selected,
    testID,
    theme,
    secondTheme,
}: ThemeTileProps) => {
    const isTablet = useIsTablet();
    const styles = getStyleSheet(activeTheme);
    const {width: deviceWidth} = useWindowDimensions();

    const layoutStyle = useMemo(() => {
        const tilesPerLine = isTablet ? 4 : 2;
        const fullWidth = deviceWidth - 40;

        return {
            container: {
                width: (fullWidth / tilesPerLine) - TILE_PADDING,
            },
            thumbnail: {
                width: (fullWidth / tilesPerLine) - (TILE_PADDING),
            },
        };
    }, [isTablet, deviceWidth]);

    const onPressHandler = useCallback(() => {
        action(actionValue);
    }, [action, actionValue]);

    return (
        <TouchableOpacity
            onPress={onPressHandler}
            style={[styles.container, layoutStyle.container]}
            testID={testID}
        >
            <View style={[styles.imageWrapper, layoutStyle.thumbnail]}>
                {secondTheme ? (
                    <View style={styles.splitThumbnail}>
                        {[theme, secondTheme].map((halfTheme, index) => (
                            <View
                                key={halfTheme.type}
                                style={[styles.thumbnailHalf, {width: layoutStyle.thumbnail.width / 2}]}
                            >
                                <View style={{marginLeft: index ? -layoutStyle.thumbnail.width / 2 : 0}}>
                                    <ThemeThumbnail
                                        borderColorBase={selected ? activeTheme.buttonBg : activeTheme.centerChannelBg}
                                        borderColorMix={selected ? activeTheme.buttonBg : changeOpacity(activeTheme.centerChannelColor, 0.16)}
                                        theme={halfTheme}
                                        width={layoutStyle.thumbnail.width}
                                    />
                                </View>
                            </View>
                        ))}
                    </View>
                ) : (
                    <ThemeThumbnail
                        borderColorBase={selected ? activeTheme.buttonBg : activeTheme.centerChannelBg}
                        borderColorMix={selected ? activeTheme.buttonBg : changeOpacity(activeTheme.centerChannelColor, 0.16)}
                        theme={theme}
                        width={layoutStyle.thumbnail.width}
                    />
                )}
                {selected && (
                    <CompassIcon
                        name='check-circle'
                        size={31.2}
                        style={styles.check}
                        testID={`${testID}.selected`}
                    />
                )}
            </View>
            {label}
        </TouchableOpacity>
    );
};

type ThemeTilesProps = {
    allowedThemeKeys: string[];
    onThemeChange: (v: string) => void;
    selectedTheme: string | undefined;
}
export const ThemeTiles = ({allowedThemeKeys, onThemeChange, selectedTheme}: ThemeTilesProps) => {
    const theme = useTheme();
    const intl = useIntl();

    const styles = getStyleSheet(theme);
    if (!selectedTheme) {
        return null;
    }

    const themeKeys = allowedThemeKeys.filter((key) => Preferences.THEMES[key as ThemeKey]) as Array<'quartz' | 'onyx'>;
    const showSystem = themeKeys.includes('quartz') && themeKeys.includes('onyx');

    const renderTile = (key: string, label: keyof typeof THEME_LABELS, tileTheme: Theme, secondTheme?: Theme) => (
        <ThemeTile
            key={key}
            label={(
                <Text style={styles.label}>
                    {intl.formatMessage(THEME_LABELS[label])}
                </Text>
            )}
            action={onThemeChange}
            actionValue={key}
            selected={selectedTheme.toLowerCase() === key}
            testID={`theme_display_settings.${key}.option`}
            theme={tileTheme}
            secondTheme={secondTheme}
            activeTheme={theme}
        />
    );

    return (
        <View style={styles.tilesContainer}>
            {themeKeys.map((key) => renderTile(key, Preferences.THEMES[key].type as keyof typeof THEME_LABELS, Preferences.THEMES[key]))}
            {showSystem && renderTile(SYSTEM_THEME_KEY, 'System', Preferences.THEMES.quartz, Preferences.THEMES.onyx)}
        </View>
    );
};

// Theme saved when the user picks System: today's OS colors, so clients that don't know System still show them.
export const getSystemThemeToSave = (): Theme => ({...getDefaultThemeByAppearance(), type: 'System'});
