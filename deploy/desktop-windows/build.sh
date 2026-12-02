#!/usr/bin/env bash
# Railway에서 한 번 돌고 끝나는 윈도우 빌더. 커밋의 desktop/를 NSIS 설치 파일로 만들어 R2에 올린다.
# 비밀 값(GitHub 토큰, R2 키)은 출력하지 않는다. 그래서 set -x를 쓰지 않는다.
# 로컬 시험: ORLU_SOURCE_DIR(이 경로에서 clone), ORLU_COMMIT(커밋). R2 변수가 없으면 올리지 않는다.
set -euo pipefail

commit="${ORLU_COMMIT:-${RAILWAY_GIT_COMMIT_SHA:-}}"
if [ -z "$commit" ]; then
    echo "빌드할 커밋을 알 수 없습니다(RAILWAY_GIT_COMMIT_SHA 또는 ORLU_COMMIT)." >&2
    exit 1
fi

src=/work/orlu
rm -rf "$src"
if [ -n "${ORLU_SOURCE_DIR:-}" ]; then
    git -c safe.directory='*' clone --quiet "$ORLU_SOURCE_DIR" "$src"
    git -C "$src" checkout --quiet "$commit"
else
    if [ -z "${GITHUB_TOKEN:-}" ]; then
        echo "GITHUB_TOKEN이 없습니다." >&2
        exit 1
    fi

    # 토큰을 주소에 넣지 않고 헤더로만 넘긴다. -c 값은 checkout의 지연 받기에도 이어진다
    header="AUTHORIZATION: basic $(printf 'x-access-token:%s' "$GITHUB_TOKEN" | base64 -w0)"
    git -c "http.https://github.com/.extraheader=$header" clone --quiet --filter=blob:none --no-checkout --sparse https://github.com/builder-shin/orlu.git "$src"
    # 저장소 전체를 체크아웃하면 지연 받기 요청이 너무 커서 GitHub가 400을 돌려준다. 빌드에 필요한 desktop/만 받는다.
    git -C "$src" sparse-checkout set desktop
    git -c "http.https://github.com/.extraheader=$header" -C "$src" checkout --quiet "$commit"
fi

cd "$src/desktop"
version=$(bash scripts/autoupdate/version.sh "$commit")
published=$(node scripts/autoupdate/r2.mjs published win)
echo "commit=$commit version=$version published=${published:-none}"
# 예전 배포를 다시 돌려도(Redeploy, Rollback) 낮은 버전이 최신을 덮지 않게 한다
if ! node scripts/autoupdate/r2.mjs is-newer "$version" "$published"; then
    echo "already published $version (server=${published:-none})"
    exit 0
fi

npm ci --no-audit --no-fund
bash scripts/autoupdate/prepare-windows-natives.sh
npm run build-prod

# electron-builder(app-builder)의 8분할 다운로드는 재시도 뒤 깨진 Electron zip을 남길 때가 있다
# (zip: not a valid zip file, electron.exe ENOENT). 체크섬을 확인하며 미리 받고, electron-builder는 풀기만 하게 한다.
electron_zip=""
for attempt in 1 2 3; do
    electron_zip=$(node --input-type=module -e "
import {createRequire} from 'node:module';
import {downloadArtifact} from '@electron/get';
const require = createRequire(process.cwd() + '/');
console.log(await downloadArtifact({version: require('electron/package.json').version, platform: 'win32', arch: 'x64', artifactName: 'electron', checksums: require('electron/checksums.json')}));
") && break
    echo "Electron zip 받기 실패 ($attempt/3)" >&2
    sleep 5
done
[ -n "$electron_zip" ] || exit 1

publish=never
if [ -n "${ORLU_R2_BUCKET:-}" ]; then
    publish=always
fi
ORLU_RELEASE_VERSION="$version" npx electron-builder --win nsis --x64 -c.npmRebuild=false -c.electronDownload.cache="$(dirname "$electron_zip")" --publish "$publish"
if [ "$publish" = always ]; then
    node scripts/autoupdate/r2.mjs prune win 3
fi

ls -la release
cat release/latest.yml
