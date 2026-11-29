// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {test} from '@playwright/test';

import {SUBPATH_DEFAULT} from '../containers/constants';
import {bootEnvMatches, restartOrluContainer} from '../containers/stack';

import {getAdminClient} from './init';

import {testConfig} from '@/test_config';
import {disableTlsVerificationForSelfSignedProxy} from '@/util';

/**
 * Restarts the server with a single MM_* env var set to `value` if it isn't already, for boot-only
 * settings that can't be changed via patchConfig on a running server.
 *
 * Only checks bootEnvOverrides bookkeeping, not the server's actual reported config, so keys
 * always recomputed by structuralEnv() (orlu_container.ts) win over this regardless — a
 * caller touching one of those needs its own post-restart check.
 */
export async function ensureServerEnv(key: string, value: string): Promise<void> {
    if (!testConfig.useTestContainers) {
        test.skip(true, 'Skipping test - server env restart requires PW_USE_TESTCONTAINERS=true');
        return;
    }

    try {
        const env = {[key]: value};
        if (!bootEnvMatches(env)) {
            await restartOrluContainer(env);
        }
    } catch (error) {
        test.skip(true, `Skipping test - server env "${key}" restart failed: ${String(error)}`);
    }
}

/** Restarts the server with the baseline internal SiteURL if a prior override set it to something else. */
export async function ensureInternalSiteUrl(): Promise<void> {
    if (!testConfig.useTestContainers) {
        return;
    }

    const override = testConfig.bootEnvOverrides.ORLU_SERVICESETTINGS_SITEURL;
    if (override === undefined || override === testConfig.internalBaseURL) {
        return;
    }

    await restartOrluContainer({ORLU_SERVICESETTINGS_SITEURL: testConfig.internalBaseURL});
}

/**
 * Restarts the server with ServiceSettings.SiteURL set to the host-reachable baseURL, if it
 * isn't already, and confirms the running server reports that value, skipping the test otherwise.
 *
 * This persists once set: restartOrluContainer() merges env, so every spec sharing this
 * reused server afterward also sees the host-facing SiteURL. Only call this when a spec genuinely
 * needs a host-reachable SiteURL. Undo with ensureInternalSiteUrl().
 */
export async function ensureSiteUrl(): Promise<void> {
    if (!testConfig.useTestContainers) {
        test.skip(true, 'Skipping test - SiteURL restart requires PW_USE_TESTCONTAINERS=true');
        return;
    }

    try {
        const env = {ORLU_SERVICESETTINGS_SITEURL: testConfig.baseURL};
        if (!bootEnvMatches(env)) {
            await restartOrluContainer(env);
        }

        const {adminClient} = await getAdminClient();
        const config = await adminClient.getConfig();
        if (config.ServiceSettings.SiteURL !== testConfig.baseURL) {
            throw new Error(
                `ServiceSettings.SiteURL is "${config.ServiceSettings.SiteURL}" after restart, expected ` +
                    `"${testConfig.baseURL}".`,
            );
        }
    } catch (error) {
        test.skip(true, `Skipping test - SiteURL check failed: ${String(error)}`);
    }
}

function subpathBaseURL(): string {
    return `${testConfig.nginxUrl}${SUBPATH_DEFAULT}`;
}

/**
 * Fails immediately unless the server booted with PW_SERVER_DEPLOY=subpath. Does not restart.
 */
export function requireSubpathServer(): string {
    if (!testConfig.useTestContainers || !testConfig.nginxUrl) {
        throw new Error('requireSubpathServer requires PW_USE_TESTCONTAINERS=true with the nginx service enabled.');
    }

    const target = subpathBaseURL();
    if (testConfig.baseURL !== target) {
        throw new Error(
            `Server is not in subpath mode (baseURL is "${testConfig.baseURL}", expected "${target}"). ` +
                'Run subpath specs with PW_SERVER_DEPLOY=subpath (e.g. via "--project subpath").',
        );
    }

    if (testConfig.sslServer) {
        disableTlsVerificationForSelfSignedProxy();
    }

    return target;
}
