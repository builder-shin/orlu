#!/usr/bin/env bash
# launchd가 5분마다 부르는 맥 빌더. origin/main의 마지막 desktop 커밋이 아직 게시되지 않았으면
# Developer ID로 서명·공증한 zip/dmg(x64, arm64)를 만들어 R2에 올린다.
# 비밀값(R2 키)은 키체인에서 읽고 출력하지 않는다. 그래서 set -x를 쓰지 않는다.
# 시험용 환경 변수: ORLU_BUILDER_BASE, ORLU_BUILDER_LOG_DIR, ORLU_BUILDER_DRY_RUN, ORLU_UPDATES_URL
set -euo pipefail

BASE="${ORLU_BUILDER_BASE:-$HOME/Library/Application Support/orlu-desktop-builder}"
LOGDIR="${ORLU_BUILDER_LOG_DIR:-$HOME/Library/Logs/orlu-desktop-builder}"
SRC="$BASE/orlu"
mkdir -p "$LOGDIR"
if [ -z "${ORLU_BUILDER_DRY_RUN:-}" ]; then
    exec >>"$LOGDIR/run-$(date +%Y%m%d).log" 2>&1
    find "$LOGDIR" -name 'run-*.log' -mtime +14 -delete
fi

# 잠자기나 강제 종료로 남은 잠금이 빌더를 영영 멈추지 않게, 2시간 넘은 잠금은 지운다
if [ -d "$BASE/lock" ] && [ -n "$(find "$BASE/lock" -maxdepth 0 -mmin +120)" ]; then
    echo "$(date '+%F %T') removing stale lock"
    rmdir "$BASE/lock"
fi
if ! mkdir "$BASE/lock" 2>/dev/null; then
    echo "$(date '+%F %T') already running"
    exit 0
fi

COMMIT=
VERSION=
on_exit() {
    local status=$?
    if [ "$status" -ne 0 ] && [ -z "${ORLU_BUILDER_DRY_RUN:-}" ] && [ -n "$COMMIT" ] && [ "$(cat "$BASE/last-failed-commit" 2>/dev/null)" != "$COMMIT" ]; then
        osascript -e "display notification \"$VERSION 빌드 실패. 로그: $LOGDIR\" with title \"orlu 데스크톱 빌더\"" || true
        echo "$COMMIT" >"$BASE/last-failed-commit"
    fi
    rmdir "$BASE/lock"
}
trap on_exit EXIT

git -C "$SRC" fetch --quiet origin main
COMMIT=$(git -C "$SRC" log -1 --format=%H origin/main -- desktop)
git -C "$SRC" checkout --quiet --force --detach "$COMMIT"
cd "$SRC/desktop"
VERSION=$(bash scripts/autoupdate/version.sh "$COMMIT")
PUBLISHED=$(node scripts/autoupdate/r2.mjs published mac)

if [ -n "${ORLU_BUILDER_DRY_RUN:-}" ]; then
    echo "commit=$COMMIT version=$VERSION published=$PUBLISHED"
    exit 0
fi
if [ "$VERSION" = "$PUBLISHED" ]; then
    echo "$(date '+%F %T') already published $VERSION"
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

args=(--mac zip dmg --x64 --arm64 --publish always)
if [ -n "${ORLU_MAC_PROVISIONING_PROFILE:-}" ]; then
    args+=("-c.mac.provisioningProfile=$ORLU_MAC_PROVISIONING_PROFILE")
fi
ORLU_RELEASE_VERSION="$VERSION" npx electron-builder "${args[@]}"
node scripts/autoupdate/r2.mjs prune mac 3
echo "$(date '+%F %T') published $VERSION"
