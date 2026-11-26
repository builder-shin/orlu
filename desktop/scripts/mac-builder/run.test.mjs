// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.
// run.sh를 작은 가짜 저장소와 가짜 명령(npm, npx, security, osascript, R2 정리)으로 돌려 본다.
import assert from 'node:assert/strict';
import {execFile, execFileSync, spawn} from 'node:child_process';
import fs from 'node:fs';
import http from 'node:http';
import os from 'node:os';
import path from 'node:path';
import {after, before, test} from 'node:test';
import {fileURLToPath} from 'node:url';
import {promisify} from 'node:util';

const here = path.dirname(fileURLToPath(import.meta.url));
const runSh = path.join(here, 'run.sh');
const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'orlu-mac-builder-'));
const gitEnv = {...process.env, GIT_CONFIG_GLOBAL: '/dev/null', GIT_CONFIG_NOSYSTEM: '1', GIT_AUTHOR_NAME: 'test', GIT_AUTHOR_EMAIL: 'test@example.com', GIT_COMMITTER_NAME: 'test', GIT_COMMITTER_EMAIL: 'test@example.com'};

let published = null; // null이면 404
let server;
let remote;
let version;

const write = (file, text, mode) => {
    fs.mkdirSync(path.dirname(file), {recursive: true});
    fs.writeFileSync(file, text, {mode});
};

before(async () => {
    server = http.createServer((req, res) => {
        if (published === null) {
            res.statusCode = 404;
            res.end();
        } else {
            res.end(`version: ${published}\n`);
        }
    });
    await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));

    // 빌드에 필요한 스크립트만 담은 원격 저장소
    const work = path.join(tmp, 'work');
    const git = (...args) => execFileSync('git', ['-C', work, ...args], {env: gitEnv, stdio: 'pipe'});
    fs.mkdirSync(work);
    git('init', '-q', '-b', 'main');
    for (const name of ['version.sh', 'r2.mjs']) {
        write(path.join(work, 'desktop/scripts/autoupdate', name), fs.readFileSync(path.join(here, '../autoupdate', name)));
    }
    write(path.join(work, 'desktop/package-lock.json'), '{}');
    git('add', '.');
    git('commit', '-qm', 'desktop');
    remote = path.join(tmp, 'remote.git');
    execFileSync('git', ['clone', '-q', '--bare', work, remote], {env: gitEnv});
    version = execFileSync('bash', [path.join(work, 'desktop/scripts/autoupdate/version.sh')], {env: gitEnv, encoding: 'utf8'}).trim();

    // 가짜 명령. 부른 내용을 calls.log에 남긴다
    const bin = path.join(tmp, 'bin');
    const calls = path.join(tmp, 'calls.log');
    write(path.join(bin, 'npm'), `#!/bin/bash\necho "npm $*" >>"${calls}"\n`, 0o755);
    write(path.join(bin, 'npx'), `#!/bin/bash\necho "npx $*" >>"${calls}"\nmkdir -p release/$ORLU_RELEASE_VERSION && touch release/$ORLU_RELEASE_VERSION/app.zip\n`, 0o755);
    write(path.join(bin, 'security'), '#!/bin/bash\necho fake-secret\n', 0o755);
    write(path.join(bin, 'osascript'), `#!/bin/bash\necho "osascript" >>"${calls}"\n`, 0o755);
    write(path.join(bin, 'node'), `#!/bin/bash\nif [ "$2" = prune ]; then echo "prune $3" >>"${calls}"; exit 0; fi\nexec "${process.execPath}" "$@"\n`, 0o755);
});

after(() => {
    server.close();
    fs.rmSync(tmp, {recursive: true, force: true});
});

let count = 0;
function makeBase() {
    const base = path.join(tmp, `base-${count++}`);
    execFileSync('git', ['clone', '-q', remote, path.join(base, 'orlu')], {env: gitEnv});
    write(path.join(base, 'config.env'), 'ORLU_R2_ENDPOINT=https://r2.example\nORLU_R2_BUCKET=bucket\nAPPLE_KEYCHAIN_PROFILE=profile\n');
    fs.rmSync(path.join(tmp, 'calls.log'), {force: true});
    return base;
}

async function run(base, extraEnv = {}) {
    const env = {
        ...gitEnv,
        PATH: `${path.join(tmp, 'bin')}:/usr/bin:/bin:/usr/sbin:/sbin`,
        ORLU_BUILDER_BASE: base,
        ORLU_BUILDER_LOG_DIR: path.join(base, 'logs'),
        ORLU_UPDATES_URL: `http://127.0.0.1:${server.address().port}`,
        ...extraEnv,
    };
    let code = 0;
    try {
        await promisify(execFile)('bash', [runSh], {env});
    } catch (error) {
        code = error.code;
    }
    const logs = path.join(base, 'logs');
    const log = fs.readdirSync(logs).map((f) => fs.readFileSync(path.join(logs, f), 'utf8')).join('');
    const callsFile = path.join(tmp, 'calls.log');
    const calls = fs.existsSync(callsFile) ? fs.readFileSync(callsFile, 'utf8') : '';
    return {code, log, calls};
}

test('builds, prunes and records the version when it is not published yet', async () => {
    published = null;
    const base = makeBase();
    const r = await run(base);
    assert.equal(r.code, 0, r.log);
    assert.match(r.calls, /npx electron-builder .*--publish always/);
    assert.match(r.calls, /prune mac/);
    assert.equal(fs.readFileSync(path.join(base, 'last-published'), 'utf8').trim(), version);
});

test('removes old release output before building', async () => {
    published = null;
    const base = makeBase();
    const old = path.join(base, 'orlu/desktop/release/6.4.0/old.zip');
    write(old, 'old');
    await run(base);
    assert.equal(fs.existsSync(old), false);
});

test('skips when a newer version is already published', async () => {
    published = '6.4.999';
    const base = makeBase();
    const r = await run(base);
    assert.equal(r.code, 0, r.log);
    assert.doesNotMatch(r.calls, /electron-builder/);
    assert.match(r.log, /already published/);
});

test('does not rebuild a version it published after latest-mac.yml was rolled back', async () => {
    published = '6.4.0';
    const base = makeBase();
    fs.writeFileSync(path.join(base, 'last-published'), `${version}\n`);
    const r = await run(base);
    assert.equal(r.code, 0, r.log);
    assert.doesNotMatch(r.calls, /electron-builder/);
});

test('exits when a running builder holds the lock', async () => {
    published = '6.4.999';
    const base = makeBase();

    // ': '를 붙여야 bash가 sleep으로 바뀌지 않고 명령줄에 run.sh가 남는다
    const holder = spawn('bash', ['-c', 'sleep 30; :', 'run.sh']);
    fs.symlinkSync(String(holder.pid), path.join(base, 'lock'));
    try {
        const r = await run(base);
        assert.equal(r.code, 0, r.log);
        assert.match(r.log, /already running/);
        assert.equal(fs.readlinkSync(path.join(base, 'lock')), String(holder.pid));
    } finally {
        holder.kill();
    }
});

test('takes over a lock left by a process that is gone', async () => {
    published = '6.4.999';
    const base = makeBase();
    fs.symlinkSync('99999', path.join(base, 'lock'));
    const r = await run(base);
    assert.equal(r.code, 0, r.log);
    assert.match(r.log, /already published/);
    assert.equal(fs.existsSync(path.join(base, 'lock')), false);
});

test('fails and notifies once when the update server cannot be reached', async () => {
    const base = makeBase();
    const unreachable = {ORLU_UPDATES_URL: 'http://127.0.0.1:9'};
    const first = await run(base, unreachable);
    assert.notEqual(first.code, 0);
    assert.doesNotMatch(first.calls, /electron-builder/);
    assert.equal((first.calls.match(/osascript/g) || []).length, 1);
    fs.rmSync(path.join(tmp, 'calls.log'), {force: true});
    const second = await run(base, unreachable);
    assert.doesNotMatch(second.calls, /osascript/);
});
