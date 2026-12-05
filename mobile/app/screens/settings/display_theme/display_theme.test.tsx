// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {fireEvent, screen, waitFor} from '@testing-library/react-native';
import React from 'react';
import {BackHandler} from 'react-native';

import {savePreference} from '@actions/remote/preference';
import {Preferences, Screens} from '@constants';
import {getDefaultThemeByAppearance, useTheme} from '@context/theme';
import {navigateBack} from '@screens/navigation';
import {useCurrentScreen} from '@store/navigation_store';
import {renderWithIntl} from '@test/intl-test-helper';

import DisplayTheme from './display_theme';

jest.mock('@screens/navigation', () => ({
    navigateBack: jest.fn(),
}));
jest.mock('@context/theme', () => ({
    useTheme: jest.fn(),
    getDefaultThemeByAppearance: jest.fn(),
}));
jest.mock('@actions/remote/preference');
jest.mock('@store/navigation_store');

jest.mocked(useTheme).mockReturnValue(Preferences.THEMES.quartz);
jest.mocked(getDefaultThemeByAppearance).mockReturnValue(Preferences.THEMES.quartz);

const displayThemeOtherProps = {
    currentTeamId: '1',
    currentUserId: '1',
};

describe('DisplayTheme', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    it('should render with a few themes, quartz selected', () => {
        renderWithIntl(
            <DisplayTheme
                allowedThemeKeys={['quartz', 'onyx']}
                {...displayThemeOtherProps}
            />);

        expect(screen.getByTestId('theme_display_settings.quartz.option')).toBeTruthy();
        expect(screen.getByTestId('theme_display_settings.quartz.option.selected')).toBeTruthy();

        expect(screen.getByTestId('theme_display_settings.onyx.option')).toBeTruthy();
        expect(screen.queryByTestId('theme_display_settings.onyx.option.selected')).toBeFalsy();
    });

    it('shows a system option when light and dark are both allowed and saves it as System', async () => {
        renderWithIntl(
            <DisplayTheme
                allowedThemeKeys={['quartz', 'onyx']}
                {...displayThemeOtherProps}
            />,
        );

        fireEvent.press(screen.getByTestId('theme_display_settings.system.option'));

        await waitFor(() => {
            expect(savePreference).toHaveBeenCalledWith(
                expect.any(String),
                expect.arrayContaining([
                    expect.objectContaining({
                        category: 'theme',
                        value: expect.stringContaining('"type":"System"'),
                    }),
                ]),
            );
        });
    });

    it('hides the system option when only one theme is allowed', () => {
        renderWithIntl(
            <DisplayTheme
                allowedThemeKeys={['onyx']}
                {...displayThemeOtherProps}
            />,
        );

        expect(screen.queryByTestId('theme_display_settings.system.option')).toBeNull();
    });

    it('should render with custom theme, current theme is custom', () => {
        jest.mocked(useTheme).mockImplementation(() => ({...Preferences.THEMES.quartz, type: 'custom'}));

        renderWithIntl(
            <DisplayTheme
                allowedThemeKeys={['quartz', 'custom']}
                {...displayThemeOtherProps}
            />);

        expect(screen.getByTestId('theme_display_settings.custom.option')).toBeTruthy();
        expect(screen.getByTestId('theme_display_settings.custom.option.selected')).toBeTruthy();
    });

    it('should render with custom theme (default) and user change to quartz (non-custom)', async () => {
        jest.mocked(useTheme).mockImplementation(() => ({...Preferences.THEMES.quartz, type: 'custom'}));

        renderWithIntl(
            <DisplayTheme
                allowedThemeKeys={['quartz', 'custom']}
                {...displayThemeOtherProps}
            />);

        expect(screen.getByTestId('theme_display_settings.custom.option')).toBeTruthy();
        expect(screen.getByTestId('theme_display_settings.custom.option.selected')).toBeTruthy();

        const quartzTile = screen.getByTestId('theme_display_settings.quartz.option');

        fireEvent.press(quartzTile);

        await waitFor(() => {
            expect(savePreference).toHaveBeenCalledWith(
                expect.any(String),
                expect.arrayContaining([
                    expect.objectContaining({
                        category: 'theme',
                        value: expect.stringContaining('"type":"Quartz"'),
                    }),
                ]),
            );
            expect(savePreference).toHaveBeenCalledTimes(1);
        });

        // since we're mocking useTheme and savePreference, savePreference will post changes to the backend API, and upon success,
        // it will update the `theme` preference via useTheme hook.
        jest.mocked(useTheme).mockImplementation(() => ({...Preferences.THEMES.quartz, type: 'Quartz'}));

        // clearing the savePreference mock to show that it will not be called again after re-rendering the component
        jest.mocked(savePreference).mockClear();

        screen.rerender(
            <DisplayTheme
                allowedThemeKeys={['quartz', 'custom']}
                {...displayThemeOtherProps}
            />,
        );

        expect(savePreference).toHaveBeenCalledTimes(0);

        expect(screen.getByTestId('theme_display_settings.quartz.option.selected')).toBeTruthy();
    });

    it('should render only with custom theme, it gets de-selected, and then user re-selects it', async () => {
        jest.mocked(useTheme).mockImplementation(() => ({...Preferences.THEMES.quartz, type: 'custom'}));

        renderWithIntl(
            <DisplayTheme
                allowedThemeKeys={[]}
                {...displayThemeOtherProps}
            />);

        jest.mocked(useTheme).mockImplementation(() => ({...Preferences.THEMES.quartz, type: 'Quartz'}));

        screen.rerender(
            <DisplayTheme
                allowedThemeKeys={[]}
                {...displayThemeOtherProps}
            />);

        const customTile = screen.getByTestId('theme_display_settings.custom.option');

        fireEvent.press(customTile);

        await waitFor(() => {
            expect(savePreference).toHaveBeenCalledWith(
                expect.any(String),
                expect.arrayContaining([
                    expect.objectContaining({
                        category: 'theme',
                        value: expect.stringContaining('"type":"custom"'),
                    }),
                ]),
            );
        });
    });

    it('should render quartz, then a different client set the theme to custom, and this client should render custom and automatically switch to it', () => {
        renderWithIntl(
            <DisplayTheme
                allowedThemeKeys={['quartz']}
                {...displayThemeOtherProps}
            />);

        expect(screen.queryByTestId('theme_display_settings.custom.option.selected')).toBeFalsy();

        jest.mocked(useTheme).mockImplementation(() => ({...Preferences.THEMES.quartz, type: 'custom'}));

        screen.rerender(
            <DisplayTheme
                allowedThemeKeys={['quartz']}
                {...displayThemeOtherProps}
            />);

        expect(screen.getByTestId('theme_display_settings.custom.option.selected')).toBeTruthy();
    });

    it('should not call popTopScreen (closes the screen) when changing theme', async () => {
        renderWithIntl(
            <DisplayTheme
                allowedThemeKeys={['quartz', 'onyx']}
                {...displayThemeOtherProps}
            />,
        );

        const onyxTile = screen.getByTestId('theme_display_settings.onyx.option');

        fireEvent.press(onyxTile);

        jest.mocked(useTheme).mockImplementation(() => ({...Preferences.THEMES.quartz, type: 'Onyx'}));

        screen.rerender(
            <DisplayTheme
                allowedThemeKeys={['quartz', 'onyx']}
                {...displayThemeOtherProps}
            />,
        );

        await waitFor(() => {
            expect(screen.getByTestId('theme_display_settings.onyx.option.selected')).toBeTruthy();
        });

        expect(navigateBack).toHaveBeenCalledTimes(0);
    });

    it('should call navigateBack when Android back button is pressed', () => {
        jest.mocked(useCurrentScreen).mockImplementation(() => Screens.SETTINGS_DISPLAY_THEME);
        const androidBackButtonHandler = jest.spyOn(BackHandler, 'addEventListener');

        renderWithIntl(
            <DisplayTheme
                allowedThemeKeys={['quartz', 'custom']}
                {...displayThemeOtherProps}
            />,
        );

        // simulate Android back button press
        androidBackButtonHandler.mock.calls[0][1]();

        expect(navigateBack).toHaveBeenCalledTimes(1);
    });

    it('should allow user to select two different themes using normal interaction', async () => {
        jest.useFakeTimers();

        const numOfSavePreferenceCalls = 2;
        renderWithIntl(
            <DisplayTheme
                allowedThemeKeys={['quartz', 'onyx']}
                {...displayThemeOtherProps}
            />,
        );

        const onyxTile = screen.getByTestId('theme_display_settings.onyx.option');

        fireEvent.press(onyxTile);

        jest.advanceTimersByTime(750);
        jest.useRealTimers();

        await waitFor(() => {
            expect(savePreference).toHaveBeenCalledWith(
                expect.any(String),
                expect.arrayContaining([
                    expect.objectContaining({
                        category: 'theme',
                        value: expect.stringContaining('"type":"Onyx"'),
                    }),
                ]),
            );
            expect(savePreference).toHaveBeenCalledTimes(1);
        });

        jest.useFakeTimers();
        jest.advanceTimersByTime(750);

        const quartzTile = screen.getByTestId('theme_display_settings.quartz.option');

        fireEvent.press(quartzTile);

        // firing quartzTile will not cause the savePreference to be called again since we have the prevent double tap
        expect(savePreference).toHaveBeenCalledTimes(numOfSavePreferenceCalls);

        jest.useRealTimers();
    });

    it('should not allow user to select a theme rapidly', async () => {
        const numOfSavePreferenceCalls = 1;
        renderWithIntl(
            <DisplayTheme
                allowedThemeKeys={['quartz', 'onyx']}
                {...displayThemeOtherProps}
            />,
        );

        const onyxTile = screen.getByTestId('theme_display_settings.onyx.option');

        fireEvent.press(onyxTile);

        await waitFor(() => {
            expect(savePreference).toHaveBeenCalledWith(
                expect.any(String),
                expect.arrayContaining([
                    expect.objectContaining({
                        category: 'theme',
                        value: expect.stringContaining('"type":"Onyx"'),
                    }),
                ]),
            );
            expect(savePreference).toHaveBeenCalledTimes(numOfSavePreferenceCalls);
        });

        const quartzTile = screen.getByTestId('theme_display_settings.quartz.option');

        fireEvent.press(quartzTile);

        // firing quartzTile will not cause the savePreference to be called again since we have the prevent double tap
        expect(savePreference).toHaveBeenCalledTimes(numOfSavePreferenceCalls);
    });
});
