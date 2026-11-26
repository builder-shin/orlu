# 데스크톱 자동 업데이트 구현 계획

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** main에 `desktop/` 변경이 들어가면 윈도우(Railway)와 맥(이 맥의 launchd)이 빌드해 Cloudflare R2에 올리고, 설치된 orlu 앱이 electron-updater로 받아 다음 실행 때 설치한다.

**Architecture:** electron-builder 설정이 릴리스 환경 변수(`ORLU_RELEASE_VERSION`)를 받으면 버전과 업데이트 주소를 넣는다. 두 빌더는 같은 스크립트(`desktop/scripts/release/`)로 버전을 정하고, 이미 올라간 버전인지 확인하고, 오래된 파일을 정리한다. 앱의 `UpdateNotifier`는 직접 쓴 `latest.txt` 확인 대신 `electron-updater`의 `autoUpdater`를 쓰고, 기존 알림과 다운로드 메뉴 UI를 재사용한다.

**Tech Stack:** Electron 45, electron-builder 26.6.0, electron-updater 6.8.3, @aws-sdk/client-s3 3.1162.0, bash, Docker(node:24 + wine), launchd, Cloudflare R2

**Spec:** `docs/superpowers/specs/2026-11-26-desktop-auto-update-design.md`

## Global Constraints

- 브랜치: `feat/desktop-auto-update`(PR #18의 `ci/desktop-windows-build`에서 갈라짐). main에 직접 커밋하지 않는다. main에 force push 하지 않는다.
- 버전: `6.4.N`, `N = git rev-list --count <커밋> -- desktop`. 각 자리는 0~65535.
- 업데이트 주소: `https://updates.beginbuddy.com/win`, `https://updates.beginbuddy.com/mac`. R2 경로: `win/`, `mac/`.
- R2 보관: 플랫폼마다 최근 3개 버전. `latest.yml`, `latest-mac.yml`은 지우지 않고, 설치 파일보다 나중에 올린다.
- 업데이트 확인: 켤 때 한 번(기존 5초 지연), 그 뒤 6시간(21600000ms)마다.
- 설치는 앱을 끌 때나 사용자가 "재시작해서 업데이트"를 누를 때만 한다. 자동 확인이 실패하면 로그만 남긴다.
- 비밀값(R2 키, GitHub 토큰, Apple 암호)은 Railway 변수와 이 맥 키체인에만 둔다. 스크립트에 `set -x`를 쓰지 않고, 비밀값을 출력하지 않는다.
- R2 접속 환경 변수 이름: `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `ORLU_R2_ENDPOINT`(`https://<계정ID>.r2.cloudflarestorage.com`), `ORLU_R2_BUCKET`.
- 의존성은 정확한 버전으로 고정한다: `electron-updater@6.8.3`(dependencies), `@aws-sdk/client-s3@3.1162.0`(devDependencies).
- 새 UI 문구는 `i18n/en.json`과 `i18n/ko.json` 둘 다 넣는다.
- 커밋: Conventional Commits. type/scope는 영어, 요약은 한국어. 작성자는 `builder-shin <root.jwshin@gmail.com>`. AI 언급이나 Co-Authored-By는 넣지 않는다.
- 외부에 영향을 주는 일(Railway 서비스 만들기, R2·Apple 설정, launchd 등록, main 푸시)은 Task 8에서 사용자 확인을 받은 뒤에만 한다.

## Review Focus

1. 오프라인이거나 `updates.beginbuddy.com`이 응답하지 않을 때의 자동 확인: 창이 뜨지 않고 로그만 남으며, 6시간 뒤 다시 확인한다. → Task 3 테스트 `should only log when an automatic check fails`
2. `latest.yml`이 아직 없는 설치 파일을 가리켜 다운로드가 실패할 때(`error` 이벤트): 앱이 계속 돌고 로그만 남는다. → Task 3 테스트 `should only log updater errors`
3. 버전 정렬: 6.4.10이 6.4.9보다 새 버전이다(문자열 정렬이면 틀림). → Task 2 테스트 `keeps newest versions by semver`
4. 같은 버전을 다시 올리지 않기: 이미 올라간 버전이면 두 빌더 모두 빌드하지 않고 끝낸다. → Task 2 테스트 `parseLatestVersion`, Task 6 Step 4
5. 맥 빌더가 겹쳐 실행될 때(빌드가 5분보다 오래 걸림): 두 번째 실행은 바로 끝난다. → Task 6 Step 5

---

### Task 1: 릴리스 버전과 업데이트 주소 설정

**Files:**
- Modify: `desktop/electron-builder.ts` (`getMacVersions`, `config`의 `extraMetadata`, `win`, 새 `nsis`, 새 `publish`)
- Create: `desktop/scripts/release/version.sh`

**Interfaces:**
- Produces: 환경 변수 `ORLU_RELEASE_VERSION`(예: `6.4.15`)이 있을 때만 버전과 `publish`가 들어간다. `ORLU_R2_BUCKET`이 있을 때만 s3 업로드 항목이 들어간다.
- Produces: `bash desktop/scripts/release/version.sh [<커밋>]` → 표준 출력에 `6.4.N` 한 줄. 커밋을 주지 않으면 `HEAD`. N > 65535면 종료 코드 1.

- [ ] **Step 1: `version.sh` 작성**

`git -C "$(dirname "$0")/../.." rev-list --count "${1:-HEAD}" -- desktop`로 N을 구한다. 저장소 루트 기준 `desktop` 경로를 쓴다.

- [ ] **Step 2: `version.sh` 확인**

Run: `bash desktop/scripts/release/version.sh && git rev-list --count HEAD -- desktop`
Expected: 첫 줄이 `6.4.<둘째 줄 숫자>`

- [ ] **Step 3: `electron-builder.ts` 수정**

- `const releaseVersion = process.env.ORLU_RELEASE_VERSION;`
- `getMacVersions()`: `releaseVersion`이 있으면 `{bundleShortVersion: releaseVersion, bundleVersion: <releaseVersion의 patch 숫자>}`를 돌려준다. 없으면 지금 동작 그대로.
- `extraMetadata`: `releaseVersion`이 있으면 `version: releaseVersion`을 더한다.
- `publish`: `releaseVersion`이 없으면 `null`이다. 명시적으로 `null`이어야 electron-builder가 `package.json`의 저장소를 보고 GitHub 업로드를 추측하지 않는다. 있으면 다음 배열이다.
  - `{provider: 'generic', url: 'https://updates.beginbuddy.com/${os}'}`
  - `ORLU_R2_BUCKET`이 있으면 추가로 `{provider: 's3', bucket: ORLU_R2_BUCKET, endpoint: ORLU_R2_ENDPOINT, region: 'auto', path: '${os}', acl: null}`
- `win.target`: `['nsis']`.
- 새 `nsis` 항목: `{oneClick: true, perMachine: false, allowElevation: false, createDesktopShortcut: true, createStartMenuShortcut: true, artifactName: '${name}-Setup-${version}.${ext}'}`.
- `package:windows-zip`, `package:windows-msi`, `package:windows:from-mac`은 대상을 명령에 직접 주므로 그대로 둔다.

- [ ] **Step 4: 맥 `--dir` 빌드로 확인(서명 없이)**

Run:
```bash
cd desktop && npm run build-prod && ORLU_RELEASE_VERSION=6.4.99 CSC_IDENTITY_AUTO_DISCOVERY=false npx electron-builder --mac dir --arm64 --publish never
cat release/mac-arm64/orlu.app/Contents/Resources/app-update.yml
defaults read "$PWD/release/mac-arm64/orlu.app/Contents/Info.plist" CFBundleShortVersionString
A="$PWD/release/mac-arm64/orlu.app/Contents/Resources/app.asar"; (cd "$(mktemp -d)" && npx --yes @electron/asar@3.2.17 extract-file "$A" package.json && node -p "require('./package.json').version")
```
Expected: `app-update.yml`에 `provider: generic`, `url: https://updates.beginbuddy.com/mac`. 두 버전 값이 모두 `6.4.99`. asar의 `package.json`은 임시 디렉터리에 꺼내므로 `desktop/package.json`은 그대로다.

- [ ] **Step 5: 환경 변수 없이 빌드하면 업데이트 설정이 없는지 확인**

Run: `cd desktop && rm -rf release && CSC_IDENTITY_AUTO_DISCOVERY=false npx electron-builder --mac dir --arm64 --publish never && ls release/mac-arm64/orlu.app/Contents/Resources/app-update.yml`
Expected: `No such file or directory`

- [ ] **Step 6: Commit**

```bash
git add desktop/electron-builder.ts desktop/scripts/release/version.sh
git commit -m "build(desktop): 릴리스 버전과 업데이트 주소 설정 추가"
```

### Task 2: 게시 버전 확인과 R2 정리 스크립트

**Files:**
- Create: `desktop/scripts/release/r2.mjs`
- Create: `desktop/scripts/release/r2.test.mjs`
- Modify: `desktop/package.json` (devDependency `@aws-sdk/client-s3@3.1162.0`, 스크립트 `"test:release": "node --test scripts/release/*.test.mjs"`)

**Interfaces:**
- Produces: `export function parseLatestVersion(text: string): string | null`. `latest.yml`이나 `latest-mac.yml` 내용에서 첫 `version:` 값을 돌려준다.
- Produces: `export function selectKeysToDelete(keys: string[], keep: number): string[]`. 한 경로(`win/` 또는 `mac/`)의 객체 키 목록에서 최근 `keep`개 버전이 아닌 파일 키만 돌려준다. 키 이름의 첫 `\d+\.\d+\.\d+`를 버전으로 보고, `semver`로 정렬한다. 버전이 없는 키(`latest*.yml`)는 돌려주지 않는다.
- Produces(CLI):
  - `node desktop/scripts/release/r2.mjs published <win|mac>`: `https://updates.beginbuddy.com/<os>/latest.yml`(맥은 `latest-mac.yml`)의 버전을 출력한다. 404나 네트워크 오류면 빈 줄을 출력하고 종료 코드 0. 주소의 앞부분은 `ORLU_UPDATES_URL`로 바꿀 수 있다(기본 `https://updates.beginbuddy.com`).
  - `node desktop/scripts/release/r2.mjs prune <win|mac> [keep=3]`: R2 환경 변수로 `ListObjectsV2`(`Prefix: '<os>/'`)를 하고, `selectKeysToDelete` 결과를 `DeleteObjects`로 지운다. 지운 키를 출력한다.

- [ ] **Step 1: 실패하는 테스트 작성** (`node:test`, `node:assert/strict`)

```js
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
    assert.deepEqual(selectKeysToDelete([`mac/orlu-desktop-6.4.1-mac-x64.zip`], 3), []);
});
```

- [ ] **Step 2: 실패 확인**

Run: `cd desktop && node --test scripts/release/r2.test.mjs`
Expected: FAIL(모듈 또는 export 없음)

- [ ] **Step 3: `r2.mjs` 구현과 devDependency 추가**

`npm install --save-dev --save-exact @aws-sdk/client-s3@3.1162.0`. CLI 부분은 `import.meta.url === pathToFileURL(process.argv[1]).href`일 때만 실행한다. S3 클라이언트: `new S3Client({region: 'auto', endpoint: process.env.ORLU_R2_ENDPOINT})`. 자격 증명은 SDK 기본(환경 변수)을 쓴다.

- [ ] **Step 4: 통과 확인**

Run: `cd desktop && npm run test:release && node scripts/release/r2.mjs published mac`
Expected: 테스트 4개 PASS. R2를 아직 만들지 않았으므로 두 번째 명령은 빈 줄을 출력하고 종료 코드 0.

- [ ] **Step 5: Commit**

```bash
git add desktop/scripts/release/r2.mjs desktop/scripts/release/r2.test.mjs desktop/package.json desktop/package-lock.json
git commit -m "build(desktop): 업데이트 게시 버전 확인과 R2 정리 스크립트 추가"
```

### Task 3: 앱 업데이트를 electron-updater로 바꾸기

**Files:**
- Modify: `desktop/package.json` (dependency `electron-updater@6.8.3`)
- Modify: `desktop/src/main/updateNotifier.ts`
- Modify: `desktop/src/main/updateNotifier.test.ts`
- Modify: `desktop/src/common/config/buildConfig.ts` (`enableUpdateNotifications: true`, `updateNotificationURL` 삭제), `desktop/src/types/config.ts`(`updateNotificationURL` 필드에 다른 사용처가 없으면 삭제)
- Modify: `desktop/src/renderer/components/DownloadsDropdown/Update/UpdateAvailable.tsx`
- Modify: `desktop/i18n/en.json`, `desktop/i18n/ko.json` (키 `renderer.downloadsDropdown.Update.RestartToUpdate`: en `Restart to update`, ko `재시작해서 업데이트`)

**Interfaces:**
- Consumes: Task 1이 넣는 `app-update.yml`(설치된 앱의 resources 안). 없으면 `autoUpdater.checkForUpdates()`가 실패하고, 이 실패는 Review Focus 1대로 처리한다.
- Produces: `UpdateNotifier`의 공개 메서드는 그대로다(`checkForUpdates(manually: boolean): void`, IPC 이름 그대로). 다음이 바뀐다.
  - `performUpdateCheck(manually): Promise<UpdateInfo | null>`: 지원하지 않는 환경이면 `null`. 지원하면 `autoUpdater.checkForUpdates()`의 `isUpdateAvailable`이 참일 때 `{version: updateInfo.version}`. 오류는 잡지 않고 던진다. 그러면 기존 `checkForUpdates`의 `.catch`가 `NO_UPDATE_AVAILABLE`과 로그만 남긴다.
  - 지원하는 환경: `app.isPackaged && !isMacAppStore() && (process.platform === 'win32' || process.platform === 'darwin')`
  - 생성자: 지원하면 `autoUpdater.autoDownload = true`, `autoUpdater.autoInstallOnAppQuit = true`, `on('update-downloaded', ...)`, `on('error', ...)`(로그만 남김)을 등록한다.
  - 확인에서 새 버전을 찾으면 로그만 남긴다(다운로드는 electron-updater가 한다). `update-downloaded`가 오면 그때 기존 `onUpdateAvailable(info)`를 부른다.
  - `notifyUpgrade()`: `displayUpgrade` 대신 `NotificationManager.displayRestartToUpgrade(version, () => autoUpdater.quitAndInstall())`
  - `DOWNLOAD_UPDATE_MANUALLY` 처리: 받기가 끝났으면 `autoUpdater.quitAndInstall()`, 아니면 경고 로그.
  - `update-downloaded`의 버전이 `Config.data.skippedVersions`에 있으면 `autoInstallOnAppQuit = false`로 두고 알리지 않는다. `skipVersion()`도 `autoInstallOnAppQuit = false`로 둔다.
  - `NEXT_CHECK = 21600000`
  - `getDownloadURL`, `os` import, `net.fetch` 확인 코드는 지운다.
  - 스토어·리눅스 주소(`windowsStoreUpdateURL` 등)는 맥 앱스토어와 리눅스에서 업데이트를 건너뛰므로 쓰이지 않는다. 지우는 일은 이 계획의 범위 밖이다(설계 6.5의 "Mattermost 주소 지우기"는 `updateNotificationURL`만 지우는 것으로 좁힌다).
- Renderer: `UpdateAvailable.tsx`에서 win32와 (앱스토어가 아닌) darwin의 주 버튼은 `window.desktop.downloadUpdateManually()`를 부르고 `RestartToUpdate` 문구를 쓴다. 그 두 플랫폼에서는 "Download installer" 링크를 보이지 않는다. 리눅스와 맥 앱스토어 동작은 그대로다.

- [ ] **Step 1: 테스트를 electron-updater 기준으로 다시 쓰기**

`jest.mock('electron-updater', () => ({autoUpdater: {checkForUpdates: jest.fn(), quitAndInstall: jest.fn(), on: jest.fn(), autoDownload: false, autoInstallOnAppQuit: false}}))`. electron mock에 `app.isPackaged = true`. 각 테스트에서 `process.platform`을 `win32`로 바꾸고 되돌린다(기존 테스트 패턴). `net.fetch` 기반 기존 `performUpdateCheck` 테스트는 지운다. `update-downloaded`와 `error` 핸들러는 `autoUpdater.on.mock.calls`에서 이름으로 찾는다.

```ts
it('should check with electron-updater on packaged windows', ...)            // autoUpdater.checkForUpdates 호출됨
it('should not check on linux', ...)                                          // 호출 안 됨, performUpdateCheck → null
it('should not check when the app is not packaged', ...)                      // 호출 안 됨
it('should show restart notification when the update is downloaded', ...)     // 'update-downloaded'({version: '6.4.20'}) →
    // ipcMain.emit(UPDATE_AVAILABLE, null, '6.4.20'), displayRestartToUpgrade('6.4.20', expect.any(Function))
it('should install when DOWNLOAD_UPDATE_MANUALLY is sent after download', ...) // 받기 전: quitAndInstall 안 함, 받은 뒤: 함
it('should not install a skipped version on quit', ...)                        // skippedVersions ['6.4.20'] →
    // autoInstallOnAppQuit === false, displayRestartToUpgrade 호출 안 됨
it('should not show up-to-date dialog when a manual check fails', ...)         // checkForUpdates rejects →
    // MessageModal.showMessageModal 호출 안 됨, ipcMain.emit(NO_UPDATE_AVAILABLE)
it('should only log when an automatic check fails', ...)                       // checkForUpdates(false) + reject →
    // 모달 없음, 21600000ms 뒤 다시 확인 예약(jest fake timers)
it('should only log updater errors', ...)                                      // 'error' 핸들러에 Error → 던지지 않음, 모달 없음
```

- [ ] **Step 2: 실패 확인**

Run: `cd desktop && npx jest src/main/updateNotifier.test.ts`
Expected: FAIL(`electron-updater`를 쓰지 않아 호출 기대가 어긋남)

- [ ] **Step 3: 구현**

`npm install --save-exact electron-updater@6.8.3` 후 Interfaces대로 `updateNotifier.ts`, `buildConfig.ts`, `types/config.ts`, `UpdateAvailable.tsx`, `i18n/*.json`을 고친다. `check-build-config` 스크립트가 지운 필드를 요구하면 같이 고친다.

- [ ] **Step 4: 통과와 회귀 확인**

Run: `cd desktop && npx jest && npx tsc --noEmit -p . && npx eslint --quiet src/main/updateNotifier.ts src/main/updateNotifier.test.ts src/renderer/components/DownloadsDropdown/Update/UpdateAvailable.tsx src/common/config/buildConfig.ts && npm run check-build-config`
Expected: 전부 통과(실패 0)

- [ ] **Step 5: Commit**

```bash
git add desktop/package.json desktop/package-lock.json desktop/src desktop/i18n/en.json desktop/i18n/ko.json
git commit -m "feat(desktop): electron-updater로 자동 업데이트"
```

### Task 4: 윈도우 네이티브 모듈 준비를 공통 스크립트로

**Files:**
- Create: `desktop/scripts/release/prepare-windows-natives.sh`
- Modify: `desktop/scripts/package-windows-from-mac.sh` (백업·복원은 그대로 두고, 가운데 준비 부분만 새 스크립트 호출로 바꾼다)

**Interfaces:**
- Produces: `bash desktop/scripts/release/prepare-windows-natives.sh`(`desktop/`에서 실행). `windows-focus-assist`, `cf-prefs`, `macos-notification-state`의 `build/Release/*.node`를 지우고, `registry-js`의 윈도우 x64 바이너리를 받는다. 받은 `registry.node`의 첫 두 바이트가 `MZ`가 아니면 종료 코드 1. 백업은 하지 않는다(맥 개발 환경에서는 호출하는 쪽이 백업).

- [ ] **Step 1: 스크립트 분리**
- [ ] **Step 2: 맥에서 윈도우 zip 빌드가 그대로 되는지 확인**

Run: `cd desktop && rm -rf release && npm run package:windows:from-mac && ls release/*/ && file node_modules/registry-js/build/Release/registry.node`
Expected: `orlu-desktop-6.4.0-win-x64.zip`이 있다. `registry.node`가 `Mach-O`로 돌아와 있다.

- [ ] **Step 3: Commit**

```bash
git add desktop/scripts/release/prepare-windows-natives.sh desktop/scripts/package-windows-from-mac.sh
git commit -m "refactor(desktop): 윈도우 네이티브 모듈 준비 스크립트 분리"
```

### Task 5: 윈도우 빌더 컨테이너

**Files:**
- Create: `deploy/desktop-windows/Dockerfile`
- Create: `deploy/desktop-windows/Dockerfile.dockerignore` (`deploy/mcp/Dockerfile.dockerignore`와 같은 방식으로 `build.sh`만 넣는다)
- Create: `deploy/desktop-windows/build.sh`

**Interfaces:**
- Consumes: `version.sh`(Task 1), `r2.mjs published|prune`(Task 2), `prepare-windows-natives.sh`(Task 4), `ORLU_RELEASE_VERSION`과 `publish`(Task 1)
- Produces: 이미지 진입점 `build.sh`. 환경 변수:
  - 운영: `GITHUB_TOKEN`, `RAILWAY_GIT_COMMIT_SHA`, R2 4개(Global Constraints)
  - 로컬 시험: `ORLU_SOURCE_DIR`(GitHub 대신 이 경로에서 clone), `ORLU_COMMIT`(`RAILWAY_GIT_COMMIT_SHA` 대신)
- `build.sh` 순서(설계 6.3):
  1. clone하고 커밋을 꺼낸다. GitHub에서 받을 때는 토큰을 URL에 넣지 않고 `git -c http.https://github.com/.extraheader="AUTHORIZATION: basic <base64(x-access-token:$GITHUB_TOKEN)>"`로 넘긴다. 저장소 주소는 `https://github.com/builder-shin/orlu.git`.
  2. `version.sh <커밋>`과 `r2.mjs published win`이 같으면 `already published`를 출력하고 종료 코드 0.
  3. `npm ci` → `prepare-windows-natives.sh` → `npm run build-prod`
  4. `ORLU_RELEASE_VERSION=<버전> npx electron-builder --win nsis --x64 -c.npmRebuild=false --publish <always|never>`. `ORLU_R2_BUCKET`이 있으면 `always`, 없으면 `never`.
  5. 업로드했으면 `r2.mjs prune win 3`.
  6. `release/` 목록과 `latest.yml` 내용을 출력한다(Railway 로그에서 확인용).
- Dockerfile: `FROM node:24.16.0-bookworm`. apt로 `git`, `wine`, `wine64`를 설치한다(rcedit와 NSIS 제거 프로그램 생성에 wine이 필요). `WORKDIR /work`, `CMD ["bash", "/usr/local/bin/orlu-build-windows"]`.

- [ ] **Step 1: Dockerfile과 `build.sh` 작성**
- [ ] **Step 2: 로컬 이미지 빌드**

Run: `docker build --platform linux/amd64 -f deploy/desktop-windows/Dockerfile -t orlu-desktop-win .`
Expected: 빌드 성공

- [ ] **Step 3: 로컬 실행(업로드 없이)**

Run: `docker run --rm --platform linux/amd64 -v "$PWD":/src:ro -e ORLU_SOURCE_DIR=/src -e ORLU_COMMIT="$(git rev-parse HEAD)" orlu-desktop-win`
Expected: 로그 끝에 `orlu-desktop-Setup-6.4.N.exe`와 `latest.yml`(`version: 6.4.N`, `path: orlu-desktop-Setup-6.4.N.exe`)이 보인다. N은 `bash desktop/scripts/release/version.sh` 값과 같다.

애플 실리콘에서 x86 에뮬레이션으로 wine이 너무 느리거나 돌지 않으면, 그 사실을 ledger에 `Ruling`으로 남기고 이 확인을 Task 8.2(Railway, x86)로 넘긴다.

- [ ] **Step 4: Commit**

```bash
git add deploy/desktop-windows
git commit -m "build(deploy): 윈도우 데스크톱 빌더 컨테이너 추가"
```

### Task 6: 맥 빌더(launchd)

**Files:**
- Create: `desktop/scripts/mac-builder/run.sh`
- Create: `desktop/scripts/mac-builder/install.sh`
- Create: `desktop/scripts/mac-builder/uninstall.sh`
- Create: `desktop/scripts/mac-builder/com.beginbuddy.orlu-desktop-builder.plist` (`__RUN__`, `__PATH__`, `__LOG__` 자리 표시자)

**Interfaces:**
- Consumes: `version.sh`, `r2.mjs published|prune`, `ORLU_RELEASE_VERSION`과 `publish`
- 경로(전부 `ORLU_BUILDER_BASE`로 바꿀 수 있음, 기본 `$HOME/Library/Application Support/orlu-desktop-builder`):
  - 전용 복제본 `$BASE/orlu`, 설정 `$BASE/config.env`, 잠금 `$BASE/lock`, 실패 기록 `$BASE/last-failed-commit`, lock 파일 해시 `$BASE/lock-hash`
  - 로그 `$HOME/Library/Logs/orlu-desktop-builder/run-YYYYMMDD.log`
- `config.env`(권한 600, 비밀값 없음): `ORLU_R2_ENDPOINT`, `ORLU_R2_BUCKET`, `APPLE_KEYCHAIN_PROFILE`, `ORLU_MAC_PROVISIONING_PROFILE`(Developer ID 프로비저닝 프로파일 파일 경로)
- 비밀값: `security find-generic-password -s orlu-desktop-builder -a r2-access-key-id -w`와 `-a r2-secret-access-key -w`로 읽어 `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`에 넣는다.
- `run.sh` 순서(설계 6.4):
  1. `mkdir "$BASE/lock"`이 실패하면 `already running`을 출력하고 종료 코드 0. trap으로 잠금을 푼다.
  2. `git fetch origin main`. `COMMIT=$(git log -1 --format=%H origin/main -- desktop)`, `VERSION=$(version.sh "$COMMIT")`, `PUBLISHED=$(r2.mjs published mac)`.
  3. `ORLU_BUILDER_DRY_RUN=1`이면 `commit=<COMMIT> version=<VERSION> published=<PUBLISHED>`를 출력하고 끝낸다.
  4. `VERSION == PUBLISHED`면 `already published <VERSION>`을 출력하고 끝낸다.
  5. `git checkout --detach "$COMMIT"`. `package-lock.json` 해시가 `lock-hash`와 다르면 `npm ci`. 그다음 `npm run build-prod`.
  6. `ORLU_RELEASE_VERSION=$VERSION npx electron-builder --mac zip dmg --x64 --arm64 --publish always -c.mac.provisioningProfile="$ORLU_MAC_PROVISIONING_PROFILE"`. 공증은 `APPLE_KEYCHAIN_PROFILE` 환경 변수로 electron-builder가 한다.
  7. `r2.mjs prune mac 3`
  8. 실패하면 `last-failed-commit`이 이 커밋이 아닐 때만 `osascript -e 'display notification ...'`로 알리고, 커밋을 기록한다.
- `install.sh`:
  - `$BASE/orlu`가 없으면 지금 저장소의 `git remote get-url origin`으로 clone한다.
  - `config.env`가 없으면 빈 틀을 만들고(권한 600) 채울 항목을 출력한다.
  - plist를 `~/Library/LaunchAgents/`에 쓴다. `StartInterval` 300, `RunAtLoad` true. `PATH`는 `$(dirname "$(command -v node)")`와 `/usr/bin:/bin:/usr/sbin:/sbin`.
  - `launchctl bootstrap gui/$(id -u) <plist>`
- `uninstall.sh`: `launchctl bootout gui/$(id -u)/com.beginbuddy.orlu-desktop-builder`를 하고 plist를 지운다. `$BASE`는 남기고 경로만 알려 준다.

- [ ] **Step 1: 스크립트 4개 작성**
- [ ] **Step 2: 문법 확인**

Run: `for f in desktop/scripts/mac-builder/*.sh; do bash -n "$f" || echo "FAIL $f"; done; plutil -lint desktop/scripts/mac-builder/com.beginbuddy.orlu-desktop-builder.plist`
Expected: `FAIL` 없음, `OK`

- [ ] **Step 3: 임시 BASE로 dry-run(launchd 등록 없이)**

임시 디렉터리를 `ORLU_BUILDER_BASE`로 잡고, 그 안의 `orlu`에 이 저장소를 clone해 둔 뒤 실행한다.
Run: `ORLU_BUILDER_BASE=<임시> ORLU_BUILDER_DRY_RUN=1 bash desktop/scripts/mac-builder/run.sh`
Expected: `commit=<origin/main의 마지막 desktop 커밋> version=6.4.<N> published=` 한 줄

- [ ] **Step 4: 이미 게시된 버전이면 건너뛰는지 확인**

`ORLU_UPDATES_URL`을 `version: <Step 3의 버전>`이 든 `mac/latest-mac.yml`을 내려 주는 로컬 서버(`python3 -m http.server`)로 바꿔 dry-run 없이 실행한다.
Expected: 빌드 없이 바로 끝나고, 로그에 `already published`

- [ ] **Step 5: 겹친 실행 확인**

`mkdir <임시>/lock`을 해 둔 상태에서 실행한다.
Expected: `already running`, 종료 코드 0. 확인 뒤 잠금을 지운다.

- [ ] **Step 6: Commit**

```bash
git add desktop/scripts/mac-builder
git commit -m "build(desktop): 맥 자동 빌더 launchd 스크립트 추가"
```

### Task 7: 운영 안내 문서

**Files:**
- Create: `docs/desktop-auto-update.md`

내용(한국어, 사용자가 그대로 따라 할 수 있게):
1. 처음 한 번 설정
   - Apple(팀 `UQ8HT4Q2XM`): Developer ID Application 인증서, App ID `Orlu.Desktop`(Communication Notifications 켬), Developer ID 프로비저닝 프로파일 저장 위치, `xcrun notarytool store-credentials <프로필 이름> --apple-id <이메일> --team-id UQ8HT4Q2XM`(암호는 본인이 입력)
   - Cloudflare: R2 버킷, `updates.beginbuddy.com` 연결, 버킷 한정 읽기·쓰기 토큰
   - 키체인: `security add-generic-password -s orlu-desktop-builder -a r2-access-key-id -w`(값은 본인이 입력)와 `r2-secret-access-key`
   - GitHub: `builder-shin/orlu` Contents 읽기 전용 fine-grained 토큰
   - Railway 서비스 `orlu-desktop-win`: Dockerfile `deploy/desktop-windows/Dockerfile`, 감시 경로 `desktop/**`와 `deploy/desktop-windows/**`, 재시작 정책 Never, 변수 6개
2. 맥 빌더 설치·제거, 로그 위치, 실패 알림
3. 동료 설치 안내: 윈도우 NSIS 설치 파일(예전 zip 폴더 삭제), 맥 dmg(키체인 "항상 허용", 거부하면 다시 로그인)
4. 잘못된 빌드가 나갔을 때(설계 9장)

- [ ] **Step 1: 작성**
- [ ] **Step 2: Commit**

```bash
git add docs/desktop-auto-update.md
git commit -m "docs(desktop): 자동 업데이트 운영 안내 추가"
```

### Task 8: 실제 연결 시험(사용자 준비 뒤)

여기부터는 사용자의 계정과 기기를 쓴다. 시작하기 전에 멈추고, `docs/desktop-auto-update.md` 1장을 마쳤는지 사용자에게 확인받는다. 각 Step의 외부 작업(서비스 만들기, launchd 등록, 푸시)은 하기 전에 사용자에게 묻는다. 비밀값은 사용자가 직접 입력한다.

- [ ] **Step 1: 맥 빌더 첫 실행(설계 가정 1, 4, 5, 6)**

`install.sh`(사용자 확인 후) → 로그 확인.
Expected:
- 로그에 `notarization successful`
- `node desktop/scripts/release/r2.mjs published mac`이 `6.4.N`
- 빌드한 앱에 `spctl -a -vv`를 하면 `source=Notarized Developer ID`
- `latest-mac.yml`에 arm64와 x64 zip이 둘 다 있다
- 로그에서 `latest-mac.yml` 업로드가 zip·dmg 업로드보다 뒤에 있다
- `curl -sI https://updates.beginbuddy.com/mac/latest-mac.yml`의 `cf-cache-status`가 `HIT`가 아니다. `HIT`면 Cloudflare에서 `*.yml` 캐시를 끄는 규칙을 만들어 달라고 사용자에게 요청하고, `docs/desktop-auto-update.md`에도 적는다.

통신 알림 권한 때문에 실패하면 설계 10장 대안(권한 빼기)을 적용하고 `Ruling`으로 남긴다.

- [ ] **Step 2: Railway 윈도우 빌더(설계 가정 2, 3)**

사용자 확인 후 Railway에 `orlu-desktop-win` 서비스를 만들고 Task 7의 설정을 넣는다. 변수 값은 사용자가 Railway 화면에서 입력한다. 배포 로그를 확인한다.
Expected:
- 로그 끝에 `latest.yml`
- `r2.mjs published win`이 `6.4.N`
- 배포가 실패로 표시되지 않는다

실패하면 설계 10장의 대안 순서대로 적용하고 `Ruling`으로 남긴다.

- [ ] **Step 3: 처음부터 끝까지(사용자와 함께)**

이 맥에 dmg로 설치한다(기존 `/Applications/orlu.app` 교체). 그다음 사용자 확인을 받아 `desktop/`에 작은 변경을 main에 넣는다(PR 머지).
Expected:
- 두 빌더가 새 버전을 올린다.
- 맥 앱이 6시간 안에, 또는 "업데이트 확인" 메뉴를 누르면 받는다.
- "재시작하면 업데이트" 알림 → 재시작 뒤 `orlu 정보`에 새 버전
- 윈도우는 동료가 NSIS로 설치한 뒤 다음 릴리스에서 같은 흐름을 확인한다.
