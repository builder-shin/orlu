// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.
import assert from 'node:assert/strict';
import http from 'node:http';
import {after, before, test} from 'node:test';

import {fetchPublished, isNewer, parseLatestVersion, selectKeysToDelete} from './r2.mjs';

test('parseLatestVersion', () => {
    assert.equal(parseLatestVersion('version: 6.4.15\nfiles:\n  - url: orlu-desktop-6.4.15-mac-arm64.zip\n'), '6.4.15');
    assert.equal(parseLatestVersion(''), null);
});

test('keeps newest versions by semver', () => {
    const v = (n) => [`win/orlu-desktop-Setup-6.4.${n}.exe`, `win/orlu-desktop-Setup-6.4.${n}.exe.blockmap`];
    const keys = [...v(9), ...v(10), ...v(11), ...v(12), 'win/latest.yml'];
    assert.deepEqual(selectKeysToDelete(keys, 3).sort(), v(9).sort());
});

test('never deletes latest files', () => {
    assert.deepEqual(selectKeysToDelete(['mac/latest-mac.yml'], 0), []);
});

test('deletes nothing when there are fewer versions than keep', () => {
    assert.deepEqual(selectKeysToDelete(['mac/orlu-desktop-6.4.1-mac-x64.zip'], 3), []);
});

test('isNewer compares numerically and ignores empty values', () => {
    assert.equal(isNewer('6.4.10', '6.4.9'), true);
    assert.equal(isNewer('6.4.9', '6.4.10'), false);
    assert.equal(isNewer('6.4.9', '6.4.9'), false);
    assert.equal(isNewer('6.4.9', ''), true);
    assert.equal(isNewer('6.4.9', '6.4.8', '6.4.9'), false);
});

let server;
before(async () => {
    server = http.createServer((req, res) => {
        const {pathname} = new URL(req.url, 'http://x');
        if (pathname === '/mac/latest-mac.yml') {
            res.end('version: 6.4.15\n');
        } else if (pathname === '/win/latest.yml') {
            res.statusCode = 503;
            res.end();
        } else {
            res.statusCode = 404;
            res.end();
        }
    });
    await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
});
after(() => server.close());

const withBase = async (base, fn) => {
    const saved = process.env.ORLU_UPDATES_URL;
    process.env.ORLU_UPDATES_URL = base;
    try {
        return await fn();
    } finally {
        process.env.ORLU_UPDATES_URL = saved;
    }
};

test('fetchPublished returns the published version', async () => {
    const base = `http://127.0.0.1:${server.address().port}`;
    assert.equal(await withBase(base, () => fetchPublished('mac')), '6.4.15');
});

test('fetchPublished returns empty when nothing is published yet', async () => {
    const base = `http://127.0.0.1:${server.address().port}/empty`;
    assert.equal(await withBase(base, () => fetchPublished('mac')), '');
});

test('fetchPublished fails when the server errors', async () => {
    const base = `http://127.0.0.1:${server.address().port}`;
    await assert.rejects(withBase(base, () => fetchPublished('win')));
});

test('fetchPublished fails when the server cannot be reached', async () => {
    await assert.rejects(withBase('http://127.0.0.1:9', () => fetchPublished('win')));
});
