// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {StyleSheet, type TextStyle} from 'react-native';

export type FontTypes = 'Heading' | 'Body';
export type FontStyles = 'SemiBold' | 'Regular' | 'Light';
export type FontSizes = 25 | 50 | 75 | 100 | 200 | 300 | 400 | 500 | 600 | 700 | 800 | 900 | 1000 | 1200;

const fontStyle = StyleSheet.create({
    SemiBold: {
        fontWeight: '600',
    },
    Regular: {
        fontWeight: '400',
    },
    Light: {
        fontWeight: '300',
    },
});

const fontSize = StyleSheet.create({
    1200: {
        fontSize: 66,
        lineHeight: 48,
        letterSpacing: -0.02,
    },
    1000: {
        fontSize: 40,
        lineHeight: 48,
        letterSpacing: -0.02,
    },
    900: {
        fontSize: 36,
        lineHeight: 44,
        letterSpacing: -0.02,
    },
    800: {
        fontSize: 32,
        lineHeight: 40,
        letterSpacing: -0.01,
    },
    700: {
        fontSize: 28,
        lineHeight: 36,
    },
    600: {
        fontSize: 25,
        lineHeight: 30,
    },
    500: {
        fontSize: 22,
        lineHeight: 28,
    },
    400: {
        fontSize: 20,
        lineHeight: 28,
    },
    300: {
        fontSize: 18,
        lineHeight: 24,
    },
    200: {
        fontSize: 16,
        lineHeight: 24,
    },
    100: {
        fontSize: 14,
        lineHeight: 20,
    },
    75: {
        fontSize: 12,
        lineHeight: 16,
    },
    50: {
        fontSize: 11,
        lineHeight: 16,
    },
    25: {
        fontSize: 10,
        lineHeight: 16,
    },
});

type Typography = Pick<TextStyle, 'fontWeight' | 'fontSize' | 'fontFamily' | 'lineHeight' | 'letterSpacing'>

export const typography = (
    type: FontTypes = 'Body',
    size: FontSizes = 100,
    style?: FontStyles,
): Typography => {
    // Style defaults
    if (!style) {
        // eslint-disable-next-line no-param-reassign
        style = type === 'Heading' ? 'SemiBold' : 'Regular';
    }

    // The font file (e.g. Pretendard-SemiBold) is picked by name because
    // Android does not support font-weight strings for custom fonts and
    // iOS resolves the same name through the font's PostScript name
    return {
        fontFamily: `Pretendard-${style}`,
        ...fontSize[size],
        ...fontStyle[style],
    };
};
