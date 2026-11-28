// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {ClientLicense} from '@mattermost/types/config';

import {RESOURCE_KEYS} from 'mattermost-redux/constants/permissions_sysconsole';

import {LicenseSkus} from 'utils/constants';

import AdminDefinition from './admin_definition';
import type {Check, ConsoleAccess} from './types';

const enterpriseLicense = {IsLicensed: 'true', SkuShortName: LicenseSkus.Enterprise} as ClientLicense;
const enterpriseAdvancedLicense = {IsLicensed: 'true', SkuShortName: LicenseSkus.EnterpriseAdvanced} as ClientLicense;
const professionalLicense = {IsLicensed: 'true', SkuShortName: LicenseSkus.Professional} as ClientLicense;
const noLicense = {IsLicensed: 'false'} as ClientLicense;
const reportingAccess = {
    read: {[RESOURCE_KEYS.REPORTING.SITE_STATISTICS]: true},
    write: {[RESOURCE_KEYS.REPORTING.SITE_STATISTICS]: true},
} as ConsoleAccess;

const reporting = AdminDefinition.reporting.subsections;
type ReportingKey = keyof typeof reporting;

function isHidden(key: ReportingKey, license: ClientLicense, isSystemAdmin = true, flag = true) {
    const check: Check | undefined = reporting[key].isHidden;
    if (typeof check !== 'function') {
        return Boolean(check);
    }
    return check({FeatureFlags: {HealthDashboard: flag}}, {}, license, true, reportingAccess, undefined, isSystemAdmin);
}

describe('AdminDefinition - Site health', () => {
    test('is registered under Reporting at reporting/site_health', () => {
        expect(reporting.site_health.url).toBe('reporting/site_health');
    });

    test('is shown to a system admin with the feature flag on and an Enterprise license', () => {
        expect(isHidden('site_health', enterpriseLicense)).toBe(false);
        expect(isHidden('site_health', enterpriseAdvancedLicense)).toBe(false);
    });

    test('is hidden when the feature flag is off', () => {
        expect(isHidden('site_health', enterpriseLicense, true, false)).toBe(true);
    });

    test('is hidden below an Enterprise license', () => {
        expect(isHidden('site_health', professionalLicense)).toBe(true);
        expect(isHidden('site_health', noLicense)).toBe(true);
    });

    test('is hidden from anyone who is not a system admin', () => {
        expect(isHidden('site_health', enterpriseLicense, false)).toBe(true);
    });
});

describe('AdminDefinition - Workspace Optimization', () => {
    test('is not registered under Reporting', () => {
        expect(Object.keys(reporting)).not.toContain('workspace_optimization');
    });
});
