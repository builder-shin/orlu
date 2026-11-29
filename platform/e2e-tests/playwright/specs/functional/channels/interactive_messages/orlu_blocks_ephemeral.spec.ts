// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {
    expect,
    isWebhookTestServerReachable,
    setupWebhookTestServer,
    test,
    testConfig,
} from '@orlu/playwright-lib';

test.describe('Interactive orlu_blocks (ephemeral post)', () => {
    test(
        'renders orlu_blocks in an ephemeral post created via API',
        {tag: ['@interactive_messages', '@orlu_blocks', '@ephemeral']},
        async ({pw}) => {
            const {team, user, adminClient} = await pw.initSetup();

            const channels = await adminClient.getMyChannels(team.id);
            const townSquare = channels.find((ch) => ch.name === 'town-square');
            if (!townSquare) {
                throw new Error('Town Square channel not found');
            }

            const {channelsPage} = await pw.testBrowser.login(user);
            await channelsPage.goto(team.name, 'town-square');
            await channelsPage.toBeVisible();

            const marker = `E2E orlu_blocks ephemeral ${pw.random.id()}`;

            await adminClient.createPostEphemeral(user.id, {
                channel_id: townSquare.id,
                message: 'E2E orlu_blocks (ephemeral)',
                props: {
                    orlu_blocks: [
                        {type: 'text', text: marker},
                        {type: 'divider'},
                        {type: 'text', text: 'Second line after divider.'},
                    ],
                },
            });

            const lastPost = await channelsPage.getLastPost();
            await lastPost.toBeVisible();
            await expect(lastPost.container.getByText('(Only visible to you)', {exact: true})).toBeVisible();
            await expect(lastPost.container.locator('.mm-blocks')).toBeVisible();
            await expect(lastPost.container.getByText(marker)).toBeVisible();
            await expect(lastPost.container.getByText('Second line after divider.')).toBeVisible();
        },
    );

    test(
        'ephemeral orlu_blocks external action reaches webhook sidecar and shows integration ephemeral',
        {tag: ['@interactive_messages', '@orlu_blocks', '@ephemeral', '@external_service']},
        async ({pw, request}) => {
            test.skip(
                !(await isWebhookTestServerReachable(request)),
                [
                    `Webhook test server is not reachable at ${testConfig.webhookBaseUrl}.`,
                    'Start it from the repo: cd e2e-tests/cypress && npm run start:webhook',
                    'Or set PW_WEBHOOK_BASE_URL when it runs elsewhere.',
                ].join('\n'),
            );

            await setupWebhookTestServer(request, {
                orluBaseUrl: testConfig.internalBaseURL,
                adminUsername: testConfig.adminUsername,
                adminPassword: testConfig.adminPassword,
            });

            const {team, user, adminClient, userClient} = await pw.initSetup();

            const channels = await adminClient.getMyChannels(team.id);
            const townSquare = channels.find((ch) => ch.name === 'town-square');
            if (!townSquare) {
                throw new Error('Town Square channel not found');
            }

            const {channelsPage} = await pw.testBrowser.login(user);
            await channelsPage.goto(team.name, 'town-square');
            await channelsPage.toBeVisible();

            // Ephemeral roots have no Reply control; under CRT, integration ephemerals stay out of the center list.
            // Thread the interactive ephemeral under a normal channel post so the Thread panel can host it and the follow-up ephemeral.
            const anchorMarker = `E2E orlu_blocks anchor ${pw.random.id()}`;
            const anchor = await userClient.createPost({
                channel_id: townSquare.id,
                message: anchorMarker,
            });

            const ephemeralMarker = `E2E orlu_blocks ephemeral action ${pw.random.id()}`;
            const integrationUrl = `${testConfig.webhookInternalUrl}/orlu_blocks_integration`;

            await adminClient.createPostEphemeral(user.id, {
                channel_id: townSquare.id,
                root_id: anchor.id,
                message: 'E2E orlu_blocks (ephemeral + external action)',
                props: {
                    orlu_blocks: [
                        {type: 'text', text: ephemeralMarker},
                        {
                            type: 'button',
                            text: 'Ping integration',
                            style: 'primary',
                            action_id: 'pw_orlu_blocks_integration',
                        },
                    ],
                    orlu_blocks_actions: {
                        pw_orlu_blocks_integration: {
                            type: 'external',
                            url: integrationUrl,
                            context: {},
                        },
                    },
                },
            });

            const lastPost = await channelsPage.getLastPost();
            await lastPost.toBeVisible();
            const anchorPost = lastPost.container;
            await anchorPost.hover();
            const replyOnAnchor = anchorPost.getByRole('button', {name: 'reply'});
            await expect(replyOnAnchor).toBeVisible();
            await replyOnAnchor.click();

            const threadPanel = channelsPage.page.getByRole('region', {name: /Thread/});
            await expect(threadPanel).toBeVisible();

            // Thread RHS uses data-testid="rhsPostView", not "postView" (center channel only).
            const ephemeralInThread = threadPanel.getByTestId('rhsPostView').filter({hasText: ephemeralMarker});
            await expect(ephemeralInThread).toBeVisible();
            await ephemeralInThread.getByRole('button', {name: 'Ping integration'}).click();

            const integrationEphemeral = threadPanel
                .getByTestId('rhsPostView')
                .filter({hasText: /Playwright orlu_blocks integration OK \(user:/});
            await expect(integrationEphemeral).toBeVisible();
            await expect(integrationEphemeral.getByText('(Only visible to you)', {exact: true})).toBeVisible();
        },
    );

    test(
        'ephemeral orlu_blocks external action applies integration update in thread',
        {tag: ['@interactive_messages', '@orlu_blocks', '@ephemeral', '@external_service']},
        async ({pw, request}) => {
            test.skip(
                !(await isWebhookTestServerReachable(request)),
                [
                    `Webhook test server is not reachable at ${testConfig.webhookBaseUrl}.`,
                    'Start it from the repo: cd e2e-tests/cypress && npm run start:webhook',
                    'Or set PW_WEBHOOK_BASE_URL when it runs elsewhere.',
                ].join('\n'),
            );

            await setupWebhookTestServer(request, {
                orluBaseUrl: testConfig.internalBaseURL,
                adminUsername: testConfig.adminUsername,
                adminPassword: testConfig.adminPassword,
            });

            const {team, user, adminClient, userClient} = await pw.initSetup();

            const channels = await adminClient.getMyChannels(team.id);
            const townSquare = channels.find((ch) => ch.name === 'town-square');
            if (!townSquare) {
                throw new Error('Town Square channel not found');
            }

            const {channelsPage} = await pw.testBrowser.login(user);
            await channelsPage.goto(team.name, 'town-square');
            await channelsPage.toBeVisible();

            const anchorMarker = `E2E orlu_blocks anchor ${pw.random.id()}`;
            const anchor = await userClient.createPost({
                channel_id: townSquare.id,
                message: anchorMarker,
            });

            const ephemeralMarker = `E2E orlu_blocks ephemeral update ${pw.random.id()}`;
            const integrationUrl = `${testConfig.webhookInternalUrl}/orlu_blocks_integration_update`;

            await adminClient.createPostEphemeral(user.id, {
                channel_id: townSquare.id,
                root_id: anchor.id,
                message: 'E2E orlu_blocks (ephemeral + apply update)',
                props: {
                    orlu_blocks: [
                        {type: 'text', text: ephemeralMarker},
                        {
                            type: 'button',
                            text: 'Apply update',
                            style: 'primary',
                            action_id: 'pw_orlu_blocks_apply_update',
                        },
                    ],
                    orlu_blocks_actions: {
                        pw_orlu_blocks_apply_update: {
                            type: 'external',
                            url: integrationUrl,
                            context: {},
                        },
                    },
                },
            });

            const lastPost = await channelsPage.getLastPost();
            await lastPost.toBeVisible();
            const anchorPost = lastPost.container;
            await anchorPost.hover();
            const replyOnAnchor = anchorPost.getByRole('button', {name: 'reply'});
            await expect(replyOnAnchor).toBeVisible();
            await replyOnAnchor.click();

            const threadPanel = channelsPage.page.getByRole('region', {name: /Thread/});
            await expect(threadPanel).toBeVisible();

            const ephemeralInThread = threadPanel.getByTestId('rhsPostView').filter({hasText: ephemeralMarker});
            await expect(ephemeralInThread).toBeVisible();
            await ephemeralInThread.getByRole('button', {name: 'Apply update'}).click();

            await expect(
                threadPanel.getByTestId('rhsPostView').filter({hasText: 'PLAYWRIGHT_MM_BLOCKS_UPDATED'}),
            ).toBeVisible();
        },
    );

    test(
        'ephemeral orlu_blocks username override persists after integration update in thread',
        {tag: ['@interactive_messages', '@orlu_blocks', '@ephemeral', '@external_service']},
        async ({pw, request}) => {
            test.skip(
                !(await isWebhookTestServerReachable(request)),
                [
                    `Webhook test server is not reachable at ${testConfig.webhookBaseUrl}.`,
                    'Start it from the repo: cd e2e-tests/cypress && npm run start:webhook',
                    'Or set PW_WEBHOOK_BASE_URL when it runs elsewhere.',
                ].join('\n'),
            );

            await setupWebhookTestServer(request, {
                orluBaseUrl: testConfig.internalBaseURL,
                adminUsername: testConfig.adminUsername,
                adminPassword: testConfig.adminPassword,
            });

            const {team, user, adminClient, userClient} = await pw.initSetup();
            await adminClient.patchConfig({ServiceSettings: {EnablePostUsernameOverride: true}});

            const channels = await adminClient.getMyChannels(team.id);
            const townSquare = channels.find((ch) => ch.name === 'town-square');
            if (!townSquare) {
                throw new Error('Town Square channel not found');
            }

            const {channelsPage} = await pw.testBrowser.login(user);
            await channelsPage.goto(team.name, 'town-square');
            await channelsPage.toBeVisible();

            const anchorMarker = `E2E orlu_blocks anchor override ${pw.random.id()}`;
            const anchor = await userClient.createPost({
                channel_id: townSquare.id,
                message: anchorMarker,
            });

            const overrideAuthorName = 'Playwright orlu_blocks eph override';
            const ephemeralMarker = `E2E orlu_blocks ephemeral override ${pw.random.id()}`;
            const integrationUrl = `${testConfig.webhookInternalUrl}/orlu_blocks_integration_update`;

            await adminClient.createPostEphemeral(user.id, {
                channel_id: townSquare.id,
                root_id: anchor.id,
                message: 'E2E orlu_blocks (ephemeral + override + apply update)',
                props: {
                    from_webhook: 'true',
                    override_username: overrideAuthorName,
                    orlu_blocks: [
                        {type: 'text', text: ephemeralMarker},
                        {
                            type: 'button',
                            text: 'Apply update',
                            style: 'primary',
                            action_id: 'pw_orlu_blocks_apply_update_eph_override',
                        },
                    ],
                    orlu_blocks_actions: {
                        pw_orlu_blocks_apply_update_eph_override: {
                            type: 'external',
                            url: integrationUrl,
                            context: {},
                        },
                    },
                },
            });

            const lastPost = await channelsPage.getLastPost();
            await lastPost.toBeVisible();
            const anchorPost = lastPost.container;
            await anchorPost.hover();
            const replyOnAnchor = anchorPost.getByRole('button', {name: 'reply'});
            await expect(replyOnAnchor).toBeVisible();
            await replyOnAnchor.click();

            const threadPanel = channelsPage.page.getByRole('region', {name: /Thread/});
            await expect(threadPanel).toBeVisible();

            const ephemeralInThread = threadPanel.getByTestId('rhsPostView').filter({hasText: ephemeralMarker});
            await expect(ephemeralInThread).toBeVisible();

            const author = ephemeralInThread.locator('.post__header .user-popover');
            await expect(author).toContainText(overrideAuthorName);

            await ephemeralInThread.getByRole('button', {name: 'Apply update'}).click();

            const updated = threadPanel.getByTestId('rhsPostView').filter({hasText: 'PLAYWRIGHT_MM_BLOCKS_UPDATED'});
            await expect(updated).toBeVisible();
            await expect(updated.locator('.post__header .user-popover')).toContainText(overrideAuthorName);
        },
    );

    test(
        'ephemeral orlu_blocks button merges orlu_blocks_actions query with block query on integration URL',
        {tag: ['@interactive_messages', '@orlu_blocks', '@ephemeral', '@external_service']},
        async ({pw, request}) => {
            test.skip(
                !(await isWebhookTestServerReachable(request)),
                [
                    `Webhook test server is not reachable at ${testConfig.webhookBaseUrl}.`,
                    'Start it from the repo: cd e2e-tests/cypress && npm run start:webhook',
                    'Or set PW_WEBHOOK_BASE_URL when it runs elsewhere.',
                ].join('\n'),
            );

            await setupWebhookTestServer(request, {
                orluBaseUrl: testConfig.internalBaseURL,
                adminUsername: testConfig.adminUsername,
                adminPassword: testConfig.adminPassword,
            });

            const {team, user, adminClient, userClient} = await pw.initSetup();

            const channels = await adminClient.getMyChannels(team.id);
            const townSquare = channels.find((ch) => ch.name === 'town-square');
            if (!townSquare) {
                throw new Error('Town Square channel not found');
            }

            const {channelsPage} = await pw.testBrowser.login(user);
            await channelsPage.goto(team.name, 'town-square');
            await channelsPage.toBeVisible();

            const anchorMarker = `E2E orlu_blocks eph query anchor ${pw.random.id()}`;
            const anchor = await userClient.createPost({
                channel_id: townSquare.id,
                message: anchorMarker,
            });

            const ephemeralMarker = `E2E orlu_blocks eph query merge ${pw.random.id()}`;
            const integrationUrl = `${testConfig.webhookInternalUrl}/orlu_blocks_integration_echo_query`;

            await adminClient.createPostEphemeral(user.id, {
                channel_id: townSquare.id,
                root_id: anchor.id,
                message: 'E2E orlu_blocks (ephemeral + query merge)',
                props: {
                    orlu_blocks: [
                        {type: 'text', text: ephemeralMarker},
                        {
                            type: 'button',
                            text: 'Run query merge',
                            style: 'primary',
                            action_id: 'pw_orlu_blocks_query_btn_eph',
                            query: {cli: 'from_block'},
                        },
                    ],
                    orlu_blocks_actions: {
                        pw_orlu_blocks_query_btn_eph: {
                            type: 'external',
                            url: integrationUrl,
                            query: {srv: 'from_action'},
                            context: {},
                        },
                    },
                },
            });

            const lastPost = await channelsPage.getLastPost();
            await lastPost.toBeVisible();
            const anchorPost = lastPost.container;
            await anchorPost.hover();
            await anchorPost.getByRole('button', {name: 'reply'}).click();

            const threadPanel = channelsPage.page.getByRole('region', {name: /Thread/});
            await expect(threadPanel).toBeVisible();

            const ephemeralInThread = threadPanel.getByTestId('rhsPostView').filter({hasText: ephemeralMarker});
            await expect(ephemeralInThread).toBeVisible();
            await ephemeralInThread.getByRole('button', {name: 'Run query merge'}).click();

            const integrationEphemeral = threadPanel
                .getByTestId('rhsPostView')
                .filter({hasText: /Playwright orlu_blocks query OK \(cli=from_block&srv=from_action\)/});
            await expect(integrationEphemeral).toBeVisible();
            await expect(integrationEphemeral.getByText('(Only visible to you)', {exact: true})).toBeVisible();
        },
    );

    test(
        'ephemeral orlu_blocks button block query overrides duplicate orlu_blocks_actions query keys',
        {tag: ['@interactive_messages', '@orlu_blocks', '@ephemeral', '@external_service']},
        async ({pw, request}) => {
            test.skip(
                !(await isWebhookTestServerReachable(request)),
                [
                    `Webhook test server is not reachable at ${testConfig.webhookBaseUrl}.`,
                    'Start it from the repo: cd e2e-tests/cypress && npm run start:webhook',
                    'Or set PW_WEBHOOK_BASE_URL when it runs elsewhere.',
                ].join('\n'),
            );

            await setupWebhookTestServer(request, {
                orluBaseUrl: testConfig.internalBaseURL,
                adminUsername: testConfig.adminUsername,
                adminPassword: testConfig.adminPassword,
            });

            const {team, user, adminClient, userClient} = await pw.initSetup();

            const channels = await adminClient.getMyChannels(team.id);
            const townSquare = channels.find((ch) => ch.name === 'town-square');
            if (!townSquare) {
                throw new Error('Town Square channel not found');
            }

            const {channelsPage} = await pw.testBrowser.login(user);
            await channelsPage.goto(team.name, 'town-square');
            await channelsPage.toBeVisible();

            const anchorMarker = `E2E orlu_blocks eph override anchor ${pw.random.id()}`;
            const anchor = await userClient.createPost({
                channel_id: townSquare.id,
                message: anchorMarker,
            });

            const ephemeralMarker = `E2E orlu_blocks eph query override ${pw.random.id()}`;
            const integrationUrl = `${testConfig.webhookInternalUrl}/orlu_blocks_integration_echo_query`;

            await adminClient.createPostEphemeral(user.id, {
                channel_id: townSquare.id,
                root_id: anchor.id,
                message: 'E2E orlu_blocks (ephemeral + query override)',
                props: {
                    orlu_blocks: [
                        {type: 'text', text: ephemeralMarker},
                        {
                            type: 'button',
                            text: 'Override dup key',
                            style: 'primary',
                            action_id: 'pw_orlu_blocks_query_override_eph',
                            query: {dup: 'from_block'},
                        },
                    ],
                    orlu_blocks_actions: {
                        pw_orlu_blocks_query_override_eph: {
                            type: 'external',
                            url: integrationUrl,
                            query: {dup: 'from_action'},
                            context: {},
                        },
                    },
                },
            });

            const lastPost = await channelsPage.getLastPost();
            await lastPost.toBeVisible();
            const anchorPost = lastPost.container;
            await anchorPost.hover();
            await anchorPost.getByRole('button', {name: 'reply'}).click();

            const threadPanel = channelsPage.page.getByRole('region', {name: /Thread/});
            await expect(threadPanel).toBeVisible();

            const ephemeralInThread = threadPanel.getByTestId('rhsPostView').filter({hasText: ephemeralMarker});
            await expect(ephemeralInThread).toBeVisible();
            await ephemeralInThread.getByRole('button', {name: 'Override dup key'}).click();

            await expect(threadPanel.getByText('Playwright orlu_blocks query OK (dup=from_block)')).toBeVisible();
        },
    );

    test(
        'ephemeral orlu_blocks static_select merges action and element query on integration URL',
        {tag: ['@interactive_messages', '@orlu_blocks', '@ephemeral', '@external_service']},
        async ({pw, request}) => {
            test.skip(
                !(await isWebhookTestServerReachable(request)),
                [
                    `Webhook test server is not reachable at ${testConfig.webhookBaseUrl}.`,
                    'Start it from the repo: cd e2e-tests/cypress && npm run start:webhook',
                    'Or set PW_WEBHOOK_BASE_URL when it runs elsewhere.',
                ].join('\n'),
            );

            await setupWebhookTestServer(request, {
                orluBaseUrl: testConfig.internalBaseURL,
                adminUsername: testConfig.adminUsername,
                adminPassword: testConfig.adminPassword,
            });

            const {team, user, adminClient, userClient} = await pw.initSetup();

            const channels = await adminClient.getMyChannels(team.id);
            const townSquare = channels.find((ch) => ch.name === 'town-square');
            if (!townSquare) {
                throw new Error('Town Square channel not found');
            }

            const {channelsPage} = await pw.testBrowser.login(user);
            await channelsPage.goto(team.name, 'town-square');
            await channelsPage.toBeVisible();

            const anchorMarker = `E2E orlu_blocks eph select query anchor ${pw.random.id()}`;
            const anchor = await userClient.createPost({
                channel_id: townSquare.id,
                message: anchorMarker,
            });

            const ephemeralMarker = `E2E orlu_blocks eph static_select query ${pw.random.id()}`;
            const integrationUrl = `${testConfig.webhookInternalUrl}/orlu_blocks_integration_echo_query`;

            await adminClient.createPostEphemeral(user.id, {
                channel_id: townSquare.id,
                root_id: anchor.id,
                message: 'E2E orlu_blocks (ephemeral + static_select query)',
                props: {
                    orlu_blocks: [
                        {type: 'text', text: ephemeralMarker},
                        {
                            type: 'static_select',
                            action_id: 'pw_orlu_blocks_static_select_query_eph',
                            placeholder: 'Pick a region',
                            query: {cli: 'from_block'},
                            options: [
                                {text: 'North', value: 'opt_north'},
                                {text: 'South', value: 'opt_south'},
                            ],
                        },
                    ],
                    orlu_blocks_actions: {
                        pw_orlu_blocks_static_select_query_eph: {
                            type: 'external',
                            url: integrationUrl,
                            query: {srv: 'from_action'},
                            context: {},
                        },
                    },
                },
            });

            const lastPost = await channelsPage.getLastPost();
            await lastPost.toBeVisible();
            const anchorPost = lastPost.container;
            await anchorPost.hover();
            await anchorPost.getByRole('button', {name: 'reply'}).click();

            const threadPanel = channelsPage.page.getByRole('region', {name: /Thread/});
            await expect(threadPanel).toBeVisible();

            const ephemeralRow = threadPanel.getByTestId('rhsPostView').filter({hasText: ephemeralMarker}).last();
            await expect(ephemeralRow).toBeVisible();

            const regionSelect = ephemeralRow.getByRole('combobox', {name: 'Pick a region'});
            await expect(regionSelect).toBeVisible();
            await regionSelect.click();
            await regionSelect.fill('Nor');
            await channelsPage.page.getByRole('option', {name: 'North'}).click();

            const integrationEphemeral = threadPanel
                .getByTestId('rhsPostView')
                .filter({hasText: /Playwright orlu_blocks query OK \(cli=from_block&srv=from_action\)/});
            await expect(integrationEphemeral).toBeVisible();
            await expect(integrationEphemeral.getByText('(Only visible to you)', {exact: true})).toBeVisible();
        },
    );

    test(
        'ephemeral orlu_blocks static_select data_source users sends selected user id to integration',
        {tag: ['@interactive_messages', '@orlu_blocks', '@ephemeral', '@external_service']},
        async ({pw, request}) => {
            test.skip(
                !(await isWebhookTestServerReachable(request)),
                [
                    `Webhook test server is not reachable at ${testConfig.webhookBaseUrl}.`,
                    'Start it from the repo: cd e2e-tests/cypress && npm run start:webhook',
                    'Or set PW_WEBHOOK_BASE_URL when it runs elsewhere.',
                ].join('\n'),
            );

            await setupWebhookTestServer(request, {
                orluBaseUrl: testConfig.internalBaseURL,
                adminUsername: testConfig.adminUsername,
                adminPassword: testConfig.adminPassword,
            });

            const {team, user, adminClient, userClient} = await pw.initSetup();

            const channels = await adminClient.getMyChannels(team.id);
            const townSquare = channels.find((ch) => ch.name === 'town-square');
            if (!townSquare) {
                throw new Error('Town Square channel not found');
            }

            const {channelsPage} = await pw.testBrowser.login(user);
            await channelsPage.goto(team.name, 'town-square');
            await channelsPage.toBeVisible();

            const anchorMarker = `E2E orlu_blocks eph ds users anchor ${pw.random.id()}`;
            const anchor = await userClient.createPost({
                channel_id: townSquare.id,
                message: anchorMarker,
            });

            const ephemeralMarker = `E2E orlu_blocks eph static_select users ${pw.random.id()}`;
            const integrationUrl = `${testConfig.webhookInternalUrl}/orlu_blocks_integration_static_select`;

            await adminClient.createPostEphemeral(user.id, {
                channel_id: townSquare.id,
                root_id: anchor.id,
                message: 'E2E orlu_blocks (ephemeral + static_select users)',
                props: {
                    orlu_blocks: [
                        {type: 'text', text: ephemeralMarker},
                        {
                            type: 'static_select',
                            action_id: 'pw_orlu_blocks_ds_users_eph',
                            placeholder: 'Pick a user',
                            data_source: 'users',
                        },
                    ],
                    orlu_blocks_actions: {
                        pw_orlu_blocks_ds_users_eph: {
                            type: 'external',
                            url: integrationUrl,
                            context: {},
                        },
                    },
                },
            });

            const lastPost = await channelsPage.getLastPost();
            await lastPost.toBeVisible();
            const anchorPost = lastPost.container;
            await anchorPost.hover();
            await anchorPost.getByRole('button', {name: 'reply'}).click();

            const threadPanel = channelsPage.page.getByRole('region', {name: /Thread/});
            await expect(threadPanel).toBeVisible();

            const ephemeralRow = threadPanel.getByTestId('rhsPostView').filter({hasText: ephemeralMarker}).last();
            await expect(ephemeralRow).toBeVisible();

            const userSelect = ephemeralRow.getByRole('combobox', {name: 'Pick a user'});
            await expect(userSelect).toBeVisible();
            await userSelect.click();
            await userSelect.fill(user.username);
            await channelsPage.page
                .getByRole('option')
                .filter({hasText: new RegExp(`@${user.username}\\b`)})
                .first()
                .click();

            const integrationEphemeral = threadPanel.getByTestId('rhsPostView').filter({
                hasText: new RegExp(`Playwright orlu_blocks static_select OK \\(selected_option: ${user.id}\\)`),
            });
            await expect(integrationEphemeral).toBeVisible();
            await expect(integrationEphemeral.getByText('(Only visible to you)', {exact: true})).toBeVisible();
        },
    );

    test(
        'ephemeral orlu_blocks static_select data_source channels sends selected channel id to integration',
        {tag: ['@interactive_messages', '@orlu_blocks', '@ephemeral', '@external_service']},
        async ({pw, request}) => {
            test.skip(
                !(await isWebhookTestServerReachable(request)),
                [
                    `Webhook test server is not reachable at ${testConfig.webhookBaseUrl}.`,
                    'Start it from the repo: cd e2e-tests/cypress && npm run start:webhook',
                    'Or set PW_WEBHOOK_BASE_URL when it runs elsewhere.',
                ].join('\n'),
            );

            await setupWebhookTestServer(request, {
                orluBaseUrl: testConfig.internalBaseURL,
                adminUsername: testConfig.adminUsername,
                adminPassword: testConfig.adminPassword,
            });

            const {team, user, adminClient, userClient} = await pw.initSetup();

            const channels = await adminClient.getMyChannels(team.id);
            const townSquare = channels.find((ch) => ch.name === 'town-square');
            if (!townSquare) {
                throw new Error('Town Square channel not found');
            }

            const {channelsPage} = await pw.testBrowser.login(user);
            await channelsPage.goto(team.name, 'town-square');
            await channelsPage.toBeVisible();

            const anchorMarker = `E2E orlu_blocks eph ds channels anchor ${pw.random.id()}`;
            const anchor = await userClient.createPost({
                channel_id: townSquare.id,
                message: anchorMarker,
            });

            const ephemeralMarker = `E2E orlu_blocks eph static_select channels ${pw.random.id()}`;
            const integrationUrl = `${testConfig.webhookInternalUrl}/orlu_blocks_integration_static_select`;

            await adminClient.createPostEphemeral(user.id, {
                channel_id: townSquare.id,
                root_id: anchor.id,
                message: 'E2E orlu_blocks (ephemeral + static_select channels)',
                props: {
                    orlu_blocks: [
                        {type: 'text', text: ephemeralMarker},
                        {
                            type: 'static_select',
                            action_id: 'pw_orlu_blocks_ds_channels_eph',
                            placeholder: 'Pick a channel',
                            data_source: 'channels',
                        },
                    ],
                    orlu_blocks_actions: {
                        pw_orlu_blocks_ds_channels_eph: {
                            type: 'external',
                            url: integrationUrl,
                            context: {},
                        },
                    },
                },
            });

            const lastPost = await channelsPage.getLastPost();
            await lastPost.toBeVisible();
            const anchorPost = lastPost.container;
            await anchorPost.hover();
            await anchorPost.getByRole('button', {name: 'reply'}).click();

            const threadPanel = channelsPage.page.getByRole('region', {name: /Thread/});
            await expect(threadPanel).toBeVisible();

            const ephemeralRow = threadPanel.getByTestId('rhsPostView').filter({hasText: ephemeralMarker}).last();
            await expect(ephemeralRow).toBeVisible();

            const channelSelect = ephemeralRow.getByRole('combobox', {name: 'Pick a channel'});
            await expect(channelSelect).toBeVisible();
            await channelSelect.click();
            await channelSelect.fill('Town');
            await channelsPage.page
                .getByRole('option', {name: /Town Square/})
                .first()
                .click();

            const integrationEphemeral = threadPanel.getByTestId('rhsPostView').filter({
                hasText: new RegExp(`Playwright orlu_blocks static_select OK \\(selected_option: ${townSquare.id}\\)`),
            });
            await expect(integrationEphemeral).toBeVisible();
            await expect(integrationEphemeral.getByText('(Only visible to you)', {exact: true})).toBeVisible();
        },
    );

    test(
        'ephemeral orlu_blocks button sends orlu_blocks_actions context to integration',
        {tag: ['@interactive_messages', '@orlu_blocks', '@ephemeral', '@external_service']},
        async ({pw, request}) => {
            test.skip(
                !(await isWebhookTestServerReachable(request)),
                [
                    `Webhook test server is not reachable at ${testConfig.webhookBaseUrl}.`,
                    'Start it from the repo: cd e2e-tests/cypress && npm run start:webhook',
                    'Or set PW_WEBHOOK_BASE_URL when it runs elsewhere.',
                ].join('\n'),
            );

            await setupWebhookTestServer(request, {
                orluBaseUrl: testConfig.internalBaseURL,
                adminUsername: testConfig.adminUsername,
                adminPassword: testConfig.adminPassword,
            });

            const {team, user, adminClient, userClient} = await pw.initSetup();

            const channels = await adminClient.getMyChannels(team.id);
            const townSquare = channels.find((ch) => ch.name === 'town-square');
            if (!townSquare) {
                throw new Error('Town Square channel not found');
            }

            const {channelsPage} = await pw.testBrowser.login(user);
            await channelsPage.goto(team.name, 'town-square');
            await channelsPage.toBeVisible();

            const anchorMarker = `E2E orlu_blocks eph context anchor ${pw.random.id()}`;
            const anchor = await userClient.createPost({
                channel_id: townSquare.id,
                message: anchorMarker,
            });

            const contextMarker = `ctx_${pw.random.id()}`;
            const ephemeralMarker = `E2E orlu_blocks eph action_context ${pw.random.id()}`;
            const integrationUrl = `${testConfig.webhookInternalUrl}/orlu_blocks_integration_echo_context`;

            await adminClient.createPostEphemeral(user.id, {
                channel_id: townSquare.id,
                root_id: anchor.id,
                message: 'E2E orlu_blocks (ephemeral + action context)',
                props: {
                    orlu_blocks: [
                        {type: 'text', text: ephemeralMarker},
                        {
                            type: 'button',
                            text: 'Verify context',
                            style: 'primary',
                            action_id: 'pw_orlu_blocks_echo_ctx_eph',
                        },
                    ],
                    orlu_blocks_actions: {
                        pw_orlu_blocks_echo_ctx_eph: {
                            type: 'external',
                            url: integrationUrl,
                            context: {test_marker: contextMarker},
                        },
                    },
                },
            });

            const lastPost = await channelsPage.getLastPost();
            await lastPost.toBeVisible();
            const anchorPost = lastPost.container;
            await anchorPost.hover();
            await anchorPost.getByRole('button', {name: 'reply'}).click();

            const threadPanel = channelsPage.page.getByRole('region', {name: /Thread/});
            await expect(threadPanel).toBeVisible();

            const ephemeralInThread = threadPanel.getByTestId('rhsPostView').filter({hasText: ephemeralMarker});
            await expect(ephemeralInThread).toBeVisible();
            await ephemeralInThread.getByRole('button', {name: 'Verify context'}).click();

            const integrationEphemeral = threadPanel
                .getByTestId('rhsPostView')
                .filter({hasText: `Playwright orlu_blocks context OK (test_marker: ${contextMarker})`});
            await expect(integrationEphemeral).toBeVisible();
            await expect(integrationEphemeral.getByText('(Only visible to you)', {exact: true})).toBeVisible();
        },
    );

    test(
        'ephemeral orlu_blocks openURL action navigates with merged action query',
        {tag: ['@interactive_messages', '@orlu_blocks', '@ephemeral']},
        async ({pw}) => {
            const {team, user, adminClient, userClient} = await pw.initSetup();

            const channels = await adminClient.getMyChannels(team.id);
            const townSquare = channels.find((ch) => ch.name === 'town-square');
            const offTopic = channels.find((ch) => ch.name === 'off-topic');
            if (!townSquare || !offTopic) {
                throw new Error('Town Square or Off-Topic channel not found');
            }

            const {channelsPage} = await pw.testBrowser.login(user);
            await channelsPage.goto(team.name, 'town-square');
            await channelsPage.toBeVisible();

            const anchorMarker = `E2E orlu_blocks eph openurl anchor ${pw.random.id()}`;
            const anchor = await userClient.createPost({
                channel_id: townSquare.id,
                message: anchorMarker,
            });

            const ephemeralMarker = `E2E orlu_blocks eph openurl ${pw.random.id()}`;
            const targetChannelPath = `/${team.name}/channels/off-topic`;

            await adminClient.createPostEphemeral(user.id, {
                channel_id: townSquare.id,
                root_id: anchor.id,
                message: 'E2E orlu_blocks (ephemeral + openURL)',
                props: {
                    orlu_blocks: [
                        {type: 'text', text: ephemeralMarker},
                        {
                            type: 'button',
                            text: 'Go to Off-Topic',
                            style: 'primary',
                            action_id: 'pw_orlu_blocks_openurl_eph',
                        },
                    ],
                    orlu_blocks_actions: {
                        pw_orlu_blocks_openurl_eph: {
                            type: 'openURL',
                            url: targetChannelPath,
                            query: {mm_openurl: 'from_action_eph'},
                        },
                    },
                },
            });

            const lastPost = await channelsPage.getLastPost();
            await lastPost.toBeVisible();
            const anchorPost = lastPost.container;
            await anchorPost.hover();
            await anchorPost.getByRole('button', {name: 'reply'}).click();

            const threadPanel = channelsPage.page.getByRole('region', {name: /Thread/});
            await expect(threadPanel).toBeVisible();

            const ephemeralInThread = threadPanel.getByTestId('rhsPostView').filter({hasText: ephemeralMarker});
            await expect(ephemeralInThread).toBeVisible();
            await ephemeralInThread.getByRole('button', {name: 'Go to Off-Topic'}).click();

            await expect(channelsPage.page).toHaveURL(/\/channels\/off-topic/);
            expect(new URL(channelsPage.page.url()).searchParams.get('mm_openurl')).toBe('from_action_eph');
        },
    );
});
