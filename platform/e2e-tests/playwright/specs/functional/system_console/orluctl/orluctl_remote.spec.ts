// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {expect, test, getRandomId, newTestPassword} from '@orlu/playwright-lib';

/**
 * @objective Verify orluctl — the same binary bundled in the server image — can administer the
 * real test server as a remote client, run from a separate container instance built from that
 * same image rather than the server's own container's `--local` unix socket.
 *
 * @precondition
 * Full (Testcontainers) mode, so a Docker network and the server image are available to build a
 * second, independent orluctl container instance from.
 */
test('creates a user through a remote orluctl container instance', {tag: '@orluctl'}, async ({pw}) => {
    await pw.ensureOrluctl();

    const {adminClient} = await pw.getAdminClient();

    const randomId = getRandomId();
    const username = `orluctluser${randomId}`;
    const email = `${username}@mmtest.com`;

    // # Create a user via orluctl running in a separate remote container instance
    const result = await pw.runOrluctl([
        'user',
        'create',
        '--username',
        username,
        '--email',
        email,
        '--password',
        newTestPassword(),
    ]);

    // * Verify the orluctl command succeeded
    expect(result.exitCode, result.output).toBe(0);

    // * Verify the user was actually created on the real server
    const createdUser = await adminClient.getUserByUsername(username);
    expect(createdUser.email).toBe(email);
});

/**
 * @objective Verify the remote orluctl container reports the same version as the server, since
 * both come from the same image — a sanity check that the "different container/instance, same
 * image" setup is actually using the image it claims to.
 *
 * @precondition
 * Full (Testcontainers) mode, so a Docker network and the server image are available to build a
 * second, independent orluctl container instance from.
 */
test('reports the same version as the server it is bundled with', {tag: '@orluctl'}, async ({pw}) => {
    await pw.ensureOrluctl();

    const {adminClient} = await pw.getAdminClient();
    const serverConfig = await adminClient.getClientConfig();

    // # Query the version reported by the remote orluctl container instance
    const result = await pw.runOrluctl(['version', '--json']);
    expect(result.exitCode, result.output).toBe(0);

    // * Verify the remote orluctl reports the same version as the server it's bundled with
    const [orluctlVersionInfo] = JSON.parse(result.output);
    expect(orluctlVersionInfo.Version).toBe(serverConfig.Version);
});
