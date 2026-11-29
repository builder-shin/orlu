// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

/**
 * System Console autotranslation settings (Site Configuration -> Localization).
 * AT-SC-01: Without EA license, feature discovery is shown.
 * AT-SC-02: With EA license, Auto-translation toggle is visible and off by default.
 * AT-SC-03: Enabling the system toggle expands provider and target language configuration.
 * AT-SC-05: Selecting LibreTranslate shows endpoint and API key fields.
 * AT-SC-07: Target languages multi-select is visible and usable.
 */

import {expect, test, hasAutotranslationLicense} from '@orlu/playwright-lib';

test.describe('System Console - Autotranslation (Localization)', () => {
    test(
        'without EA license, auto-translation shows feature discovery block',
        {
            tag: ['@autotranslation', '@system_console'],
        },
        async ({pw}) => {
            const {adminUser, adminClient} = await pw.initSetup();

            const license = await adminClient.getClientLicenseOld();
            test.skip(
                hasAutotranslationLicense(license.SkuShortName),
                'Skipping test - this test requires non-Entry/Advanced license to see feature discovery',
            );

            const {systemConsolePage} = await pw.testBrowser.login(adminUser);
            await systemConsolePage.goto();
            await systemConsolePage.toBeVisible();

            await systemConsolePage.sidebar.siteConfiguration.localization.click();
            await systemConsolePage.page.waitForURL(/\/admin_console\/site_config\/localization/);

            await expect(systemConsolePage.localization.featureDiscoveryBlock).toBeVisible();
            await expect(systemConsolePage.localization.autoTranslationSection).not.toBeVisible();
        },
    );

    test(
        'with EA license, Auto-translation toggle is visible and off by default',
        {
            tag: ['@autotranslation', '@system_console'],
        },
        async ({pw}) => {
            const {adminUser, adminClient} = await pw.initSetup();

            const license = await adminClient.getClientLicenseOld();
            test.skip(
                !hasAutotranslationLicense(license.SkuShortName),
                'Skipping test - server does not have Entry or Advanced license',
            );

            const {systemConsolePage} = await pw.testBrowser.login(adminUser);
            await systemConsolePage.goto();
            await systemConsolePage.toBeVisible();

            await systemConsolePage.sidebar.siteConfiguration.localization.click();
            await systemConsolePage.page.waitForURL(/\/admin_console\/site_config\/localization/);

            await expect(systemConsolePage.localization.autoTranslationSection).toBeVisible();
            await expect(systemConsolePage.localization.autoTranslationToggle).toBeVisible();
            // Check toggle state directly (not via unscoped text search which is flaky)
            const isOn = await systemConsolePage.localization.isToggleOn();
            expect(isOn).toBe(false);
        },
    );

    test(
        'enabling system toggle expands provider and target language configuration',
        {
            tag: ['@autotranslation', '@system_console'],
        },
        async ({pw}) => {
            const {adminUser, adminClient} = await pw.initSetup();

            const license = await adminClient.getClientLicenseOld();
            test.skip(
                !hasAutotranslationLicense(license.SkuShortName),
                'Skipping test - server does not have Entry or Advanced license',
            );

            const {systemConsolePage} = await pw.testBrowser.login(adminUser);
            await systemConsolePage.goto();
            await systemConsolePage.toBeVisible();

            await systemConsolePage.sidebar.siteConfiguration.localization.click();
            await systemConsolePage.page.waitForURL(/\/admin_console\/site_config\/localization/);

            await systemConsolePage.localization.turnOnAutoTranslation();

            await expect(systemConsolePage.localization.providerDropdown).toBeVisible();
            await expect(systemConsolePage.localization.targetLanguagesMultiSelect).toBeVisible();
        },
    );

    test(
        'selecting LibreTranslate shows endpoint and API key fields',
        {
            tag: ['@autotranslation', '@system_console'],
        },
        async ({pw}) => {
            const {adminUser, adminClient} = await pw.initSetup();

            const license = await adminClient.getClientLicenseOld();
            test.skip(
                !hasAutotranslationLicense(license.SkuShortName),
                'Skipping test - server does not have Entry or Advanced license',
            );

            const {systemConsolePage} = await pw.testBrowser.login(adminUser);
            await systemConsolePage.goto();
            await systemConsolePage.toBeVisible();

            await systemConsolePage.sidebar.siteConfiguration.localization.click();
            await systemConsolePage.page.waitForURL(/\/admin_console\/site_config\/localization/);

            await systemConsolePage.localization.turnOnAutoTranslation();

            await systemConsolePage.localization.selectTranslationProvider('LibreTranslate');

            await expect(systemConsolePage.localization.libreTranslateUrlInput).toBeVisible();
            await expect(systemConsolePage.localization.libreTranslateApiKeyInput).toBeVisible();
            await expect(systemConsolePage.localization.container.getByText(/LibreTranslate docs/i)).toBeVisible();
        },
    );

    test(
        'admin can select multiple target languages',
        {
            tag: ['@autotranslation', '@system_console'],
        },
        async ({pw}) => {
            const {adminUser, adminClient} = await pw.initSetup();

            const license = await adminClient.getClientLicenseOld();
            test.skip(
                !hasAutotranslationLicense(license.SkuShortName),
                'Skipping test - server does not have Entry or Advanced license',
            );

            const {systemConsolePage} = await pw.testBrowser.login(adminUser);
            await systemConsolePage.goto();
            await systemConsolePage.toBeVisible();

            await systemConsolePage.sidebar.siteConfiguration.localization.click();
            await systemConsolePage.page.waitForURL(/\/admin_console\/site_config\/localization/);

            // Enable autotranslation first
            await systemConsolePage.localization.turnOnAutoTranslation();

            // Verify multiselect is visible
            await expect(systemConsolePage.localization.targetLanguagesMultiSelect).toBeVisible();
            await expect(systemConsolePage.localization.container.getByText('Languages allowed')).toBeVisible();

            // Select Korean in addition to the default English (en and ko are the only shipped locales)
            const multiSelect = systemConsolePage.localization.targetLanguagesMultiSelect;
            const multiSelectInput = multiSelect.locator('input');
            const languageOptions = multiSelect.getByRole('option');

            await multiSelectInput.click();
            await languageOptions.filter({hasText: /한국어/}).click();

            // Close multiselect
            await multiSelect.press('Escape');

            // Verify both languages are selected by checking for their remove buttons in the multiselect
            const englishChip = multiSelect.getByRole('button', {name: /Remove English/});
            const koreanChip = multiSelect.getByRole('button', {name: /Remove 한국어/});

            await expect(englishChip).toBeVisible();
            await expect(koreanChip).toBeVisible();
        },
    );
});
