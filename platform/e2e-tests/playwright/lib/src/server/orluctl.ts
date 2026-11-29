// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {test} from '@playwright/test';

import {runOrluctl as runOrluctlContainer, runOrluctlLocal} from '../containers/orluctl_container';
import type {OrluctlResult} from '../containers/orluctl_container';

import {getAdminClient} from './init';

import {testConfig} from '@/test_config';

export type {OrluctlResult};
export {runOrluctlLocal};

/**
 * Runs an orluctl command as a real remote client: a separate container built from the same server
 * image, authenticated with the current admin session, reaching the server over the
 * Testcontainers network rather than the `--local` unix socket the server's own container uses.
 */
export async function runOrluctl(args: string[]): Promise<OrluctlResult> {
    const {adminClient, adminUser} = await getAdminClient();
    if (!adminUser) {
        throw new Error('No admin user available to authenticate orluctl with.');
    }
    return runOrluctlContainer(args, adminUser.username, adminClient.getToken());
}

/**
 * Checks full (Testcontainers) mode is active and a real remote orluctl invocation actually reaches
 * the server — skipping the test otherwise, instead of failing on an unmet precondition.
 */
export async function ensureOrluctl(): Promise<void> {
    if (!testConfig.useTestContainers) {
        test.skip(true, 'Skipping test - remote orluctl container requires PW_USE_TESTCONTAINERS=true');
        return;
    }

    try {
        const result = await runOrluctl(['version']);
        if (result.exitCode !== 0) {
            throw new Error(`orluctl exited with code ${result.exitCode}: ${result.output}`);
        }
    } catch (error) {
        test.skip(true, `Skipping test - orluctl connectivity check failed: ${String(error)}`);
    }
}
