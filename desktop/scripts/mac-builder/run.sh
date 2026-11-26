#!/usr/bin/env bash
# launchd가 5분마다 부르는 맥 빌더. origin/main 끝 커밋의 버전이 게시된 버전과 이 맥이 마지막으로 올린 버전보다
# 새것이면 Developer ID로 서명·공증한 zip/dmg(x64, arm64)를 만들어 R2에 올린다.
# 비밀값(R2 키)은 키체인에서 읽고 출력하지 않는다. 그래서 set -x를 쓰지 않는다.
# 시험용 환경 변수: ORLU_BUILDER_BASE, ORLU_BUILDER_LOG_DIR, ORLU_BUILDER_DRY_RUN, ORLU_UPDATES_URL
set -euo pipefail

# 경로에 공백이 있으면 node-gyp 네이티브 모듈 빌드가 깨지므로 공백 없는 곳에 둔다
BASE="${ORLU_BUILDER_BASE:-$HOME/.orlu-desktop-builder}"
LOGDIR="${ORLU_BUILDER_LOG_DIR:-$HOME/Library/Logs/orlu-desktop-builder}"
SRC="$BASE/orlu"
mkdir -p "$LOGDIR"
if [ -z "${ORLU_BUILDER_DRY_RUN:-}" ]; then
    exec >>"$LOGDIR/run-$(date +%Y%m%d).log" 2>&1
    find "$LOGDIR" -name 'run-*.log' -mtime +14 -delete
fi

# 잠금은 PID를 가리키는 심볼릭 링크다(ln -s는 원자적). 그 PID의 run.sh가 없으면 남은 잠금으로 보고 지운다
LOCK="$BASE/lock"
if ! ln -s "$$" "$LOCK" 2>/dev/null; then
    holder=$(readlink "$LOCK" || true)
    if [ -n "$holder" ] && ps -p "$holder" -o command= 2>/dev/null | grep -q run.sh; then
        echo "$(date '+%F %T') already running"
        exit 0
    fi
    echo "$(date '+%F %T') removing stale lock ($holder)"
    rm -f "$LOCK"
    if ! ln -s "$$" "$LOCK" 2>/dev/null; then
        echo "$(date '+%F %T') already running"
        exit 0
    fi
fi

COMMIT=
VERSION=
on_exit() {
    local status=$?
    if [ "$status" -ne 0 ] && [ -z "${ORLU_BUILDER_DRY_RUN:-}" ] && [ -n "$COMMIT" ] && [ "$(cat "$BASE/last-failed-commit" 2>/dev/null)" != "$COMMIT" ]; then
        osascript -e "display notification \"$VERSION 빌드 실패. 로그: $LOGDIR\" with title \"orlu 데스크톱 빌더\"" || true
        echo "$COMMIT" >"$BASE/last-failed-commit"
    fi
    if [ "$(readlink "$LOCK")" = "$$" ]; then
        rm -f "$LOCK"
    fi
}
trap on_exit EXIT

git -C "$SRC" fetch --quiet origin main

# 끝 커밋을 쓴다. version.sh가 같은 번호를 주고, 윈도우 빌더(Railway)도 푸시된 끝 커밋을 빌드한다
COMMIT=$(git -C "$SRC" rev-parse origin/main)
git -C "$SRC" checkout --quiet --force --detach "$COMMIT"
cd "$SRC/desktop"
VERSION=$(bash scripts/autoupdate/version.sh "$COMMIT")
PUBLISHED=$(node scripts/autoupdate/r2.mjs published mac)

if [ -n "${ORLU_BUILDER_DRY_RUN:-}" ]; then
    echo "commit=$COMMIT version=$VERSION published=$PUBLISHED"
    exit 0
fi
# 서버의 latest-mac.yml을 급히 되돌려도 다시 올리지 않게, 이 맥이 마지막으로 올린 버전과도 비교한다
LAST=$(cat "$BASE/last-published" 2>/dev/null || true)
if ! node scripts/autoupdate/r2.mjs is-newer "$VERSION" "$PUBLISHED" "$LAST"; then
    echo "$(date '+%F %T') already published $VERSION (server=${PUBLISHED:-none}, local=${LAST:-none})"
    exit 0
fi

echo "$(date '+%F %T') building $VERSION ($COMMIT)"
if [ -f "$BASE/config.env" ]; then
    set -a
    # shellcheck disable=SC1091
    . "$BASE/config.env"
    set +a
fi
for name in ORLU_R2_ENDPOINT ORLU_R2_BUCKET APPLE_KEYCHAIN_PROFILE; do
    if [ -z "${!name:-}" ]; then
        echo "$BASE/config.env에 $name 값이 없습니다." >&2
        exit 1
    fi
done
AWS_ACCESS_KEY_ID=$(security find-generic-password -s orlu-desktop-builder -a r2-access-key-id -w)
AWS_SECRET_ACCESS_KEY=$(security find-generic-password -s orlu-desktop-builder -a r2-secret-access-key -w)
export AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY

hash=$(shasum -a 256 package-lock.json | cut -d' ' -f1)
if [ ! -d node_modules ] || [ "$hash" != "$(cat "$BASE/lock-hash" 2>/dev/null)" ]; then
    npm ci --no-audit --no-fund
    echo "$hash" >"$BASE/lock-hash"
fi
npm run build-prod

# 릴리스마다 0.5GB쯤이라, 지난 결과물을 지워 디스크가 차지 않게 한다
rm -rf release
args=(--mac zip dmg --x64 --arm64 --publish always)
if [ -n "${ORLU_MAC_PROVISIONING_PROFILE:-}" ]; then
    args+=("-c.mac.provisioningProfile=$ORLU_MAC_PROVISIONING_PROFILE")
fi
ORLU_RELEASE_VERSION="$VERSION" npx electron-builder "${args[@]}"
echo "$VERSION" >"$BASE/last-published"
node scripts/autoupdate/r2.mjs prune mac 3
echo "$(date '+%F %T') published $VERSION"
