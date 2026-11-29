// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

// *******************************************************************
// - [#] indicates a test step (e.g. # Go to a screen)
// - [*] indicates an assertion (e.g. * Check the title)
// - Use element testID when selecting an element. Create one if none.
// *******************************************************************

import {Setup, User} from '@support/server_api';
import {
    serverOneUrl,
    siteOneUrl,
} from '@support/test_config';
import {
    AccountScreen,
    DisplaySettingsScreen,
    HomeScreen,
    LoginScreen,
    ServerScreen,
    SettingsScreen,
} from '@support/ui/screen';
import {timeouts, wait, waitForElementToBeVisible} from '@support/utils';
import {expect} from 'detox';

describe('Localization', () => {
    const serverOneDisplayName = 'Server 1';
    let testUser: any;

    beforeAll(async () => {
        const {user} = await Setup.apiInit(siteOneUrl);
        testUser = user;

        // # Patch user locale to Korean
        await User.apiPatchUser(siteOneUrl, testUser.id, {locale: 'ko'});

        // # Log in to server
        await ServerScreen.connectToServer(serverOneUrl, serverOneDisplayName);
        await LoginScreen.login(testUser);
        await waitForElementToBeVisible(element(by.text('스레드')), timeouts.ONE_MIN);
    });

    afterAll(async () => {
        // # Restore the user's locale to English so subsequent tests are not affected
        await User.apiPatchUser(siteOneUrl, testUser.id, {locale: 'en'});
        await HomeScreen.logout();
    });

    it('MM-T303 - Text looks correct when viewed in a non-English language', async () => {
        // * Verify Home screen elements are in Korean
        await waitForElementToBeVisible(element(by.text('스레드')), timeouts.TEN_SEC);
        await expect(element(by.text('채널'))).toBeVisible();
        await expect(element(by.text('개인 메시지'))).toBeVisible();
        await expect(element(by.text('채널 찾기...'))).toBeVisible();

        // # Go to Account screen
        await AccountScreen.open();
        await wait(timeouts.TWO_SEC);

        // * Verify Account screen elements are in Korean
        await expect(element(by.text('사용자 지정 상태 설정'))).toBeVisible();
        await expect(element(by.text('내 프로필'))).toBeVisible();
        await expect(element(by.text('설정'))).toBeVisible();
        await expect(element(by.text('로그아웃'))).toBeVisible();

        // # Go to Settings screen
        await AccountScreen.settingsOption.tap();

        // * Verify Settings screen title or elements
        await SettingsScreen.toBeVisible();

        // "화면" instead of "Display"
        await expect(element(by.text('화면'))).toBeVisible();

        // # Go to Display Settings
        await DisplaySettingsScreen.open();
        await DisplaySettingsScreen.toBeVisible();

        // * Verify Display Settings elements
        // "테마" instead of "Theme"
        await expect(element(by.text('테마'))).toBeVisible();

        // # Navigate back
        await DisplaySettingsScreen.back();
        await SettingsScreen.close();
    });

    it('MM-T304 - RN: No crash when the stored language is no longer supported', async () => {
        // # Change language to a removed locale (zh-TW) via API
        await User.apiPatchUser(siteOneUrl, testUser.id, {locale: 'zh-TW'});

        // # Reload the app so it picks up the new locale from the server DB.
        // Language changes via API are not picked up in real-time without a reload.
        await device.reloadReactNative();

        // # Wait for channel list to become visible without requiring bridge idle.
        // After reloadReactNative network sync keeps the bridge busy; poll without idle check.
        await waitForElementToBeVisible(element(by.id('channel_list.screen')), timeouts.ONE_MIN);

        // # Wait for network sync to settle so subsequent bridge-idle actions don't timeout
        await wait(timeouts.FIVE_SEC);

        // * Verify app is still running and not crashed (check for Home screen visibility)
        await HomeScreen.channelListTab.tap();
        await HomeScreen.toBeVisible();

        // * Verify the app falls back to the default locale (Korean)
        await expect(element(by.text('채널 찾기...'))).toBeVisible();
    });
});
