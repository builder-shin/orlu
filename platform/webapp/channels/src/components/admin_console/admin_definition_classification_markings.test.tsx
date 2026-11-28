// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {AdminConfig, ClientLicense} from '@mattermost/types/config';

import {RESOURCE_KEYS} from 'mattermost-redux/constants/permissions_sysconsole';

import {LicenseSkus} from 'utils/constants';

import AdminDefinition from './admin_definition';
import type {AdminDefinitionSubSection, Check, ConsoleAccess} from './types';

const classificationConfigEnabled = {
    FeatureFlags: {
        ClassificationMarkings: true,
    },
} as unknown as Partial<AdminConfig>;

const classificationConfigDisabled = {
    FeatureFlags: {
        ClassificationMarkings: false,
    },
} as unknown as Partial<AdminConfig>;

const consoleAccess = {
    read: {},
    write: {
        [RESOURCE_KEYS.ABOUT.EDITION_AND_LICENSE]: true,
    },
} as ConsoleAccess;

const professionalLicense = {
    IsLicensed: 'true',
    SkuShortName: LicenseSkus.Professional,
} as ClientLicense;

const enterpriseLicense = {
    IsLicensed: 'true',
    SkuShortName: LicenseSkus.Enterprise,
} as ClientLicense;

const enterpriseAdvancedLicense = {
    IsLicensed: 'true',
    SkuShortName: LicenseSkus.EnterpriseAdvanced,
} as ClientLicense;

const entryLicense = {
    IsLicensed: 'true',
    SkuShortName: LicenseSkus.Entry,
} as ClientLicense;

const unlicensed = {
    IsLicensed: 'false',
} as ClientLicense;

function isHidden(subsection: AdminDefinitionSubSection, config: Partial<AdminConfig>, license: ClientLicense) {
    const check = subsection.isHidden as Extract<Check, (...args: any[]) => boolean>;
    return check(config, {}, license, true, consoleAccess);
}

describe('AdminDefinition - Classification Markings', () => {
    const settingsSubsection = AdminDefinition.site.subsections.classification_markings;

    test('has no feature discovery page', () => {
        expect(Object.keys(AdminDefinition.site.subsections)).not.toContain('classification_markings_feature_discovery');
    });

    test('hides settings below Enterprise Advanced', () => {
        for (const license of [unlicensed, professionalLicense, enterpriseLicense]) {
            expect(isHidden(settingsSubsection, classificationConfigEnabled, license)).toBe(true);
        }
    });

    test('shows settings for Enterprise Advanced and Entry licenses', () => {
        expect(isHidden(settingsSubsection, classificationConfigEnabled, enterpriseAdvancedLicense)).toBe(false);
        expect(isHidden(settingsSubsection, classificationConfigEnabled, entryLicense)).toBe(false);
    });

    test('disables the settings page for non system admins', () => {
        const settingsDisabledCheck = settingsSubsection.isDisabled as Extract<Check, (...args: any[]) => boolean>;

        const asSystemAdmin = settingsDisabledCheck(classificationConfigEnabled, {}, enterpriseAdvancedLicense, true, consoleAccess, undefined, true);
        const asNonSystemAdmin = settingsDisabledCheck(classificationConfigEnabled, {}, enterpriseAdvancedLicense, true, consoleAccess, undefined, false);

        expect(asSystemAdmin).toBe(false);
        expect(asNonSystemAdmin).toBe(true);
    });

    test('hides settings when the Classification Markings feature flag is disabled, even with Enterprise Advanced', () => {
        expect(isHidden(settingsSubsection, classificationConfigDisabled, enterpriseAdvancedLicense)).toBe(true);
    });
});
