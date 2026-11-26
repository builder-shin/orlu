// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.
import assert from 'node:assert/strict';
import {test} from 'node:test';

import {parseLatestVersion, selectKeysToDelete} from './r2.mjs';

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
