// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import Permissions from 'mattermost-redux/constants/permissions';
import {ResourceToSysConsolePermissionsTable, RESOURCE_KEYS} from 'mattermost-redux/constants/permissions_sysconsole';
import {createSelector} from 'mattermost-redux/selectors/create_selector';
import {getLicense} from 'mattermost-redux/selectors/entities/general';
import {getMySystemPermissions, haveISystemPermission} from 'mattermost-redux/selectors/entities/roles_helpers';

import AdminDefinition from 'components/admin_console/admin_definition';

import {isEnterpriseLicense} from '../utils/license_utils';

export const getAdminDefinition = () => AdminDefinition;

export const getConsoleAccess = createSelector(
    'getConsoleAccess',
    getAdminDefinition,
    getMySystemPermissions,
    (adminDefinition, mySystemPermissions) => {
        const consoleAccess: {
            read: Record<string, boolean>;
            write: Record<string, boolean>;
        } = {
            read: {},
            write: {},
        };
        const addEntriesForKey = (entryKey: string) => {
            const permissions = ResourceToSysConsolePermissionsTable[entryKey].filter((x) => mySystemPermissions.has(x));
            consoleAccess.read[entryKey] = permissions.length !== 0;
            consoleAccess.write[entryKey] = permissions.some((permission) => permission.startsWith('sysconsole_write_'));
        };
        const mapAccessValuesForKey = (key: string) => {
            const upperKey = key.toUpperCase() as keyof typeof RESOURCE_KEYS;
            if (upperKey in RESOURCE_KEYS && typeof RESOURCE_KEYS[upperKey] === 'object') {
                Object.values(RESOURCE_KEYS[upperKey]).forEach((entry) => {
                    addEntriesForKey(entry);
                });
            } else {
                addEntriesForKey(key);
            }
        };
        Object.keys(adminDefinition).forEach(mapAccessValuesForKey);
        return consoleAccess;
    },
);

export const getShowManageUserSettings = createSelector(
    'showManageUserSettings',
    getLicense,
    (state) => state,
    (license, state) => {
        const hasWriteUserManagementPermission = haveISystemPermission(state, {permission: Permissions.SYSCONSOLE_WRITE_USERMANAGEMENT_USERS});

        const isEnterprise = isEnterpriseLicense(license);

        return hasWriteUserManagementPermission && isEnterprise;
    },
);

export const getShowLockedManageUserSettings = createSelector(
    'showLockedManageUserSettings',
    getLicense,
    (state) => state,
    (license, state) => {
        const hasWriteUserManagementPermission = haveISystemPermission(state, {permission: Permissions.SYSCONSOLE_WRITE_USERMANAGEMENT_USERS});

        const isEnterprise = isEnterpriseLicense(license);

        return hasWriteUserManagementPermission && !isEnterprise;
    },
);
