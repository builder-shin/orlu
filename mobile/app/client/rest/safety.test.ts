// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import TestHelper from '@test/test_helper';

it('submits only the reported item and requests only the reporter list', async () => {
    const client = TestHelper.createClient();
    client.doFetch = jest.fn();
    const input = {post_id: 'post', reason: 'illegal' as const, comment: 'comment'};
    await client.createSafetyReport(input);
    await client.getOwnSafetyReports(2);
    await client.getUserBlocks();
    await client.setUserBlock('peer', true);
    await client.setUserBlock('peer', false);
    expect(jest.mocked(client.doFetch).mock.calls).toEqual([
        ['/api/v4/safety/reports', {method: 'post', body: input}],
        ['/api/v4/safety/reports?scope=own&page=2&per_page=50', {method: 'get'}],
        ['/api/v4/users/me/blocks', {method: 'get'}],
        ['/api/v4/users/me/blocks/peer', {method: 'put'}],
        ['/api/v4/users/me/blocks/peer', {method: 'delete'}],
    ]);
});
