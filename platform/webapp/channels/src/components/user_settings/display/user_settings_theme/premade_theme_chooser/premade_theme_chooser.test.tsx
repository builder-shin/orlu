// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {Preferences} from '@orlu/redux/constants';

import {renderWithContext, screen, userEvent} from 'tests/react_testing_utils';

import PremadeThemeChooser from './index';

const renderChooser = (allowedThemes?: string, updateTheme = jest.fn()) => {
    return renderWithContext(
        <PremadeThemeChooser
            theme={Preferences.THEMES.quartz}
            updateTheme={updateTheme}
        />,
        {
            entities: {
                general: {
                    config: allowedThemes === undefined ? {} : {AllowedThemes: allowedThemes},
                },
            },
        },
    );
};

describe('components/user_settings/display/premade_theme_chooser', () => {
    test('renders light, dark and system options when ThemeSettings.AllowedThemes is unset', () => {
        renderChooser();

        expect(document.querySelectorAll('.premade-themes')).toHaveLength(3);
        expect(screen.getByText('Light')).toBeInTheDocument();
        expect(screen.getByText('Dark')).toBeInTheDocument();
        expect(screen.getByText('System')).toBeInTheDocument();
    });

    test('renders every option when ThemeSettings.AllowedThemes is empty or only whitespace', () => {
        renderChooser(' , ');

        expect(document.querySelectorAll('.premade-themes')).toHaveLength(3);
    });

    test('hides the system option when only one theme is allowed', () => {
        renderChooser(' onyx ,,');

        expect(document.querySelectorAll('.premade-themes')).toHaveLength(1);
        expect(screen.getByText('Dark')).toBeInTheDocument();
        expect(screen.queryByText('Light')).not.toBeInTheDocument();
        expect(screen.queryByText('System')).not.toBeInTheDocument();
    });

    test('marks the current theme as active', () => {
        renderChooser();

        expect(document.getElementById('premadeThemeQuartz')).toHaveClass('active');
        expect(document.getElementById('premadeThemeOnyx')).not.toHaveClass('active');
    });

    test('selecting system saves a System-typed theme', async () => {
        const updateTheme = jest.fn();
        renderChooser(undefined, updateTheme);

        await userEvent.click(screen.getByText('System'));

        expect(updateTheme).toHaveBeenCalledWith(expect.objectContaining({type: 'System'}));
    });
});
