// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {test, expect} from '../../fixtures/index';
import {readBadgeCount} from '../../helpers/badge';
import {demoOrluConfig} from '../../helpers/config';
import {acquireExclusiveLock} from '../../helpers/exclusiveLock';
import {loginToOrlu} from '../../helpers/login';

import {triggerTestNotification, verifyNotificationReceivedInDM} from './helpers';

test.describe('notification_trigger/desktop_notification_delivery', () => {
    test.use({appConfig: demoOrluConfig});
    test.setTimeout(120_000);

    test('MM-T1661 Desktop notifications',
        {tag: ['@P2', '@all']},
        async ({electronApp, serverMap}) => {
            if (!process.env.ORLU_TEST_SERVER_URL) {
                test.skip(true, 'ORLU_TEST_SERVER_URL required');
                return;
            }

            const releaseLock = await acquireExclusiveLock('notification-state');
            try {
                const firstServer = serverMap[demoOrluConfig.servers[0].name]?.[0]?.win;
                expect(firstServer, 'Server view must exist').toBeTruthy();

                await loginToOrlu(firstServer!);

                try {
                    await firstServer!.waitForSelector('div#CustomizeYourExperienceTour > button', {timeout: 15_000});
                } catch {
                    test.skip(true, 'CustomizeYourExperienceTour not available in this server version');
                    return;
                }

                const badgeCountReadable = process.platform === 'linux' ?
                    await electronApp.evaluate(() => Boolean(process.env.CHROME_DESKTOP)) :
                    true;

                const beforeBadge = badgeCountReadable ? await readBadgeCount(electronApp) : 0;

                await triggerTestNotification(firstServer!);

                if (badgeCountReadable && process.platform !== 'win32') {
                    await expect.poll(
                        () => readBadgeCount(electronApp),
                        {timeout: 10_000, message: 'Badge count must increment after notification'},
                    ).toBeGreaterThan(beforeBadge);
                }

                await verifyNotificationReceivedInDM(firstServer!);
            } finally {
                await releaseLock();
            }
        },
    );
});
