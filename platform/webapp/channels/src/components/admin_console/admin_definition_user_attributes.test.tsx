// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {AdminConfig, ClientLicense} from '@mattermost/types/config';

import {LicenseSkus} from 'utils/constants';

import AdminDefinition from './admin_definition';
import type {Check, ConsoleAccess} from './types';

const config = {} as Partial<AdminConfig>;

const enterpriseLicense = {
    IsLicensed: 'true',
    SkuShortName: LicenseSkus.Enterprise,
} as ClientLicense;

const professionalLicense = {
    IsLicensed: 'true',
    SkuShortName: LicenseSkus.Professional,
} as ClientLicense;

const unlicensed = {
    IsLicensed: 'false',
} as ClientLicense;

const consoleAccess = {read: {}, write: {}} as ConsoleAccess;

function isRedirectHidden(license: ClientLicense) {
    const subsection = AdminDefinition.system_attributes.subsections.user_attributes_redirect;
    const check = subsection.isHidden as Extract<Check, (...args: any[]) => boolean>;
    return check(config, {}, license, true, consoleAccess);
}

describe('AdminDefinition - user_attributes_feature_discovery', () => {
    test('is not registered', () => {
        expect(Object.keys(AdminDefinition.system_attributes.subsections)).not.toContain('user_attributes_feature_discovery');
    });
});

describe('AdminDefinition - user_attributes_redirect access gate', () => {
    test('is hidden below Enterprise license', () => {
        expect(isRedirectHidden(professionalLicense)).toBe(true);
    });

    test('is hidden when unlicensed', () => {
        expect(isRedirectHidden(unlicensed)).toBe(true);
    });

    test('is visible on Enterprise+ license', () => {
        expect(isRedirectHidden(enterpriseLicense)).toBe(false);
    });
});
