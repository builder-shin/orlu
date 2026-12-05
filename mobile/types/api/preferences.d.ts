// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

type LegacyThemeKey = 'default' | 'organization' | 'orluDark' | 'windows10';

type LegacyThemeType = 'Orlu' | 'Organization' | 'Orlu Dark' | 'Windows Dark' | 'Denim' | 'Sapphire' | 'Indigo';

type ThemeKey = 'quartz' | 'onyx' | 'custom';

// 'System' follows the OS color scheme: Quartz when light, Onyx when dark.
type ThemeType = 'Quartz' | 'Onyx' | 'System' | 'custom';

type Theme = {
    type?: ThemeType | LegacyThemeType;
    sidebarBg: string;
    sidebarText: string;
    sidebarUnreadText: string;
    sidebarTextHoverBg: string;
    sidebarTextActiveBorder: string;
    sidebarTextActiveColor: string;
    sidebarHeaderBg: string;
    sidebarHeaderTextColor: string;
    sidebarTeamBarBg: string;
    onlineIndicator: string;
    awayIndicator: string;
    dndIndicator: string;
    mentionBg: string;
    mentionColor: string;
    centerChannelBg: string;
    centerChannelColor: string;
    newMessageSeparator: string;
    linkColor: string;
    buttonBg: string;
    buttonColor: string;
    errorTextColor: string;
    mentionHighlightBg: string;
    mentionHighlightLink: string;
    codeTheme: string;
};

type ExtendedTheme = Theme & {[key: string]: string | undefined};

type ThemeTypeMap = Record<Exclude<ThemeType, 'System'> | LegacyThemeType, ThemeKey>;
