// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

// CI util unit tests: run with `node --test e2e/utils/github-actions.test.js`.

const {describe, it} = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

const {
    expandPlatformShards,
    prepareE2eMatrix,
    E2E_PLAYWRIGHT_SHARDS,
} = require('./github-actions');

const repoRoot = path.join(__dirname, '../..');
const read = (rel) => fs.readFileSync(path.join(repoRoot, rel), 'utf8');
const workflow = (file) => read(`.github/workflows/${file}`);

function jobLines(source, jobId) {
    const lines = source.split(/\r?\n/);
    const start = lines.indexOf(`  ${jobId}:`);
    assert.ok(start >= 0, `${jobId} must exist`);
    const end = lines.findIndex((line, i) => i > start && (/^ {2}\S/).test(line));
    return lines.slice(start, end === -1 ? lines.length : end);
}

const threeOs = [
    {platform: 'linux', runner: 'ubuntu-latest', url: 'https://linux.example'},
    {platform: 'macos', runner: 'macos-26', url: 'https://macos.example'},
    {platform: 'windows', runner: 'windows-2022', url: 'https://windows.example'},
];

describe('expandPlatformShards / prepareE2eMatrix', () => {
    it('shards linux×3, macos×2, windows×3', () => {
        assert.deepEqual(E2E_PLAYWRIGHT_SHARDS, {linux: 3, macos: 2, windows: 3});
    });

    it('expands each OS into i-of-n rows and keeps runner/url', () => {
        const rows = expandPlatformShards(threeOs);
        assert.equal(rows.length, 8);
        assert.deepEqual(rows.filter((r) => r.platform === 'linux').map((r) => [r.shard, r.shardDisplay]), [
            ['1-of-3', '1/3'],
            ['2-of-3', '2/3'],
            ['3-of-3', '3/3'],
        ]);
        assert.deepEqual(rows.filter((r) => r.platform === 'macos').map((r) => r.shard), ['1-of-2', '2-of-2']);
        assert.ok(rows.every((r) => r.runner && r.url));
    });

    it('canonicalizes runner-only rows', () => {
        const rows = expandPlatformShards([{runner: 'ubuntu-24.04', url: 'https://x'}]);
        assert.equal(rows.length, 3);
        assert.ok(rows.every((r) => r.platform === 'linux'));
    });

    it('groups shards by OS and counts 8 shards + 2 policy reports', () => {
        const matrix = prepareE2eMatrix(threeOs);
        assert.equal(matrix.linuxShardCount, 3);
        assert.equal(matrix.macosShardCount, 2);
        assert.equal(matrix.windowsShardCount, 3);
        assert.equal(matrix.totalReportsExpected, 10);
        assert.equal(matrix.macosRunner, 'macos-26');
        assert.equal(matrix.windows[2].shard, '3-of-3');
    });

    it('leaves missing OS matrices empty', () => {
        const matrix = prepareE2eMatrix([{platform: 'linux', runner: 'ubuntu-latest'}]);
        assert.equal(matrix.linux.length, 3);
        assert.deepEqual(matrix.macos, []);
        assert.deepEqual(matrix.windows, []);
        assert.equal(matrix.totalReportsExpected, 5);
        assert.equal(matrix.linuxRunner, 'ubuntu-latest');
        assert.equal(matrix.macosRunner, '');
    });
});

describe('e2e node_modules and Electron zip caches', () => {
    const setupDeps = read('.github/actions/e2e-setup-deps/action.yaml');

    function namedStep(name) {
        const start = setupDeps.indexOf(`- name: ${name}`);
        assert.ok(start >= 0, `${name} must exist`);
        const rest = setupDeps.slice(start);
        const next = rest.search(/\n {4}- name: /);
        return next === -1 ? rest : rest.slice(0, next);
    }

    it('restores v9 (lock+patches+nvmrc+arch) and saves with the restore primary key', () => {
        assert.match(
            namedStep('e2e/cache-node-modules'),
            /build-node-modules-v9-\$\{\{ runner\.arch \}\}-\$\{\{ hashFiles\('\*\*\/package-lock\.json', 'patches\/\*\*', '\.nvmrc'\) \}\}/,
        );
        assert.match(namedStep('e2e/cache-electron-zip'), /electron-zip-v1-\$\{\{ runner\.arch \}\}-\$\{\{ hashFiles\('package-lock\.json'\) \}\}/);
        assert.match(namedStep('e2e/save-node-modules'), /key: \$\{\{ steps\.cache-node-modules\.outputs\.cache-primary-key \}\}/);
        assert.match(namedStep('e2e/save-electron-zip'), /cache-electron-zip\.outputs\.cache-hit != 'true'/);
        assert.match(namedStep('e2e/save-electron-zip'), /cache-node-modules\.outputs\.cache-hit != 'true'/);
        assert.match(namedStep('e2e/save-node-modules'), /continue-on-error: \$\{\{ inputs\.mode == 'restore-or-install' \}\}/);
        assert.match(namedStep('e2e/save-electron-zip'), /continue-on-error: \$\{\{ inputs\.mode == 'restore-or-install' \}\}/);
        assert.match(setupDeps, /node-version-file: "\.nvmrc"/);
    });

    it('Linux/Windows install job writes caches; macOS shards restore-or-install', () => {
        assert.match(workflow('e2e-install.yml'), /mode: install/);
        const macOrRestore = /runner\.os == 'macOS' && 'restore-or-install' \|\| 'restore'/;
        for (const file of ['e2e-functional-template.yml', 'e2e-policy.yml']) {
            assert.match(workflow(file), macOrRestore);
            assert.doesNotMatch(workflow(file), /^\s+npm ci$/m);
        }
    });

    it('skips Windows OS deps on restore so shards do not hit Chocolatey', () => {
        const step = namedStep('e2e/install-os-dependencies');
        assert.match(step, /runner\.os != 'Windows' \|\| inputs\.mode != 'restore'/);
        assert.match(step, /inputs\.mode != 'install' \|\| steps\.cache-node-modules\.outputs\.cache-hit != 'true'/);
        const osDeps = read('.github/actions/install-os-dependencies/action.yaml');
        assert.doesNotMatch(osDeps, /choco install/);
        assert.doesNotMatch(osDeps, /apt-key add/);
        assert.doesNotMatch(osDeps, /openjdk-8-jre/);
        assert.match(osDeps, /gtk_package=libgtk-3-0t64/);
        assert.match(osDeps, /VERSION_ID}" = "22\.04"/);
        assert.match(osDeps, /gtk_package=libgtk-3-0/);
        assert.match(osDeps, /"\$\{gtk_package\}"/);
        assert.doesNotMatch(workflow('ci.yaml'), /choco install/);
        assert.doesNotMatch(workflow('build-for-pr.yml'), /choco install/);
        assert.doesNotMatch(workflow('nightly-main.yml'), /choco install/);
        assert.doesNotMatch(workflow('nightly-rainforest.yml'), /choco install/);
        assert.doesNotMatch(workflow('release.yaml'), /choco install/);
    });

    it('ci.yaml and build-for-pr.yml do not share the e2e v9 key', () => {
        assert.doesNotMatch(workflow('ci.yaml'), /build-node-modules-v9-/);
        assert.doesNotMatch(workflow('build-for-pr.yml'), /build-node-modules-v9-/);
    });

    it('Windows package jobs restore node_modules and do not save the Electron rebuild', () => {
        for (const [file, buildJob] of [
            ['ci.yaml', 'build-win-no-installer'],
            ['build-for-pr.yml', 'build-win-for-pr'],
        ]) {
            const source = workflow(file);
            const install = jobLines(source, 'windows-install-deps').join('\n');
            const build = jobLines(source, buildJob).join('\n');
            assert.match(install, /build-node-modules-v2-/);
            assert.match(install, /uses: actions\/cache@55cc8345863c7cc4c66a329aec7e433d2d1c52a9/);
            assert.match(build, /uses: actions\/cache\/restore@55cc8345863c7cc4c66a329aec7e433d2d1c52a9/);
            assert.doesNotMatch(build, /uses:\s*actions\/cache(?:\/save)?@/);
            assert.match(build, /build-node-modules-v2-/);
        }
    });
});

describe('CI Playwright workers and serial files', () => {
    it('keeps linux CI at 1 worker, macOS at 2, and Windows at 3', () => {
        const src = read('e2e/playwright.config.ts');
        assert.match(src, /macos-26 is 3-core \/ 7 GB/);
        assert.match(src, /case 'linux':\s*return 1;/);
        assert.match(src, /case 'darwin':[\s\S]*?return 2;/);
        assert.match(src, /case 'win32':\s*return 3;/);
    });

    it('MM-T1668 races menu quit with app close', () => {
        const src = read('e2e/specs/menu_bar/quit_menu.test.ts');
        assert.match(src, /Promise\.race\(\[clickQuitRole\(electronApp\), closePromise\]\)/);
        assert.match(src, /waitForAppClose\(electronApp, 20_000\)/);
    });

    it('closeElectronApp short-circuits when the Electron PID is already gone', () => {
        const src = read('e2e/helpers/electronApp.ts');
        assert.match(src, /if \(!pid \|\| !isProcessAlive\(pid\)\) \{/);
        assert.match(src, /attemptClose\(app, 2_000\)/);
        assert.match(src, /settleElectronClose\(closePromise, pid, 5_000\)/);
    });

    it('MM-T821 treats closeDevTools as best-effort after asserting open', () => {
        const src = read('e2e/specs/menu_bar/devtools_current_server.test.ts');
        assert.match(src, /DevTools must open for the current server webContents after menu click/);
        assert.match(src, /isRetryable: \(\) => false/);
        assert.match(src, /Promise\.race/);
    });

    it('CPA and policy files stay serial', () => {
        for (const file of [
            'e2e/specs/user_attributes/user_attributes.test.ts',
            'e2e/specs/policy/policy.test.ts',
        ]) {
            assert.match(read(file), /describe\.configure\(\{mode: 'serial'\}\)/, `${file} must stay serial`);
        }
    });
});
