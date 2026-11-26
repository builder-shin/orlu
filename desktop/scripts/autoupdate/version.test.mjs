// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.
import assert from 'node:assert/strict';
import {execFileSync} from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import {test} from 'node:test';
import {fileURLToPath} from 'node:url';

const script = path.join(path.dirname(fileURLToPath(import.meta.url)), 'version.sh');
const gitEnv = {...process.env, GIT_CONFIG_GLOBAL: '/dev/null', GIT_CONFIG_NOSYSTEM: '1', GIT_AUTHOR_NAME: 'test', GIT_AUTHOR_EMAIL: 'test@example.com', GIT_COMMITTER_NAME: 'test', GIT_COMMITTER_EMAIL: 'test@example.com'};

test('version does not go down when a branch is merged after a revert on main', () => {
    const repo = fs.mkdtempSync(path.join(os.tmpdir(), 'orlu-version-'));
    const git = (...args) => execFileSync('git', ['-C', repo, ...args], {env: gitEnv, stdio: 'pipe'});
    const write = (file, text) => {
        fs.mkdirSync(path.dirname(path.join(repo, file)), {recursive: true});
        fs.writeFileSync(path.join(repo, file), text);
    };
    const patch = () => Number(execFileSync('bash', [path.join(repo, 'desktop/scripts/autoupdate/version.sh')], {env: gitEnv, encoding: 'utf8'}).trim().split('.')[2]);

    git('init', '-q', '-b', 'main');
    write('desktop/scripts/autoupdate/version.sh', fs.readFileSync(script, 'utf8'));
    write('desktop/a.txt', 'a');
    git('add', '.');
    git('commit', '-qm', 'base');
    git('checkout', '-qb', 'feature');
    write('desktop/f.txt', 'f');
    git('add', '.');
    git('commit', '-qm', 'feature');
    git('checkout', '-q', 'main');
    write('desktop/a.txt', 'changed');
    git('commit', '-qam', 'change');
    git('revert', '--no-edit', 'HEAD');
    const before = patch();

    git('merge', '-q', '--no-ff', '--no-edit', 'feature');
    assert.ok(patch() > before, `version went from ${before} to ${patch()}`);
});
