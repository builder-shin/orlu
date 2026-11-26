#!/usr/bin/env bash
# 맥 빌더를 이 맥의 launchd에 등록한다. 다시 실행하면 run.sh와 plist를 새로 쓰고 다시 등록한다.
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
# 경로에 공백이 있으면 node-gyp 네이티브 모듈 빌드가 깨지므로 공백 없는 곳에 둔다
BASE="${ORLU_BUILDER_BASE:-$HOME/.orlu-desktop-builder}"
LOGDIR="$HOME/Library/Logs/orlu-desktop-builder"
label=com.beginbuddy.orlu-desktop-builder
plist="$HOME/Library/LaunchAgents/$label.plist"
mkdir -p "$BASE" "$LOGDIR" "$HOME/Library/LaunchAgents"

if [ ! -d "$BASE/orlu/.git" ]; then
    git clone "$(git -C "$here" remote get-url origin)" "$BASE/orlu"
fi
if [ ! -f "$BASE/config.env" ]; then
    (umask 077 && cat >"$BASE/config.env" <<'CONF'
# orlu 데스크톱 맥 빌더 설정. R2 키는 여기 말고 키체인에 둔다(docs/desktop-auto-update.md).
ORLU_R2_ENDPOINT=
ORLU_R2_BUCKET=
APPLE_KEYCHAIN_PROFILE=
ORLU_MAC_PROVISIONING_PROFILE=
CONF
    )
    echo "설정 파일을 채우세요: $BASE/config.env"
fi

# 실행 중인 스크립트를 git checkout이 덮어쓰지 않게 run.sh는 복사본을 쓴다
cp "$here/run.sh" "$BASE/run.sh"
# fnm·nvm 셸이 주는 node 경로는 셸이 끝나면 사라지므로 실제 설치 경로를 쓴다
sed -e "s#__RUN__#$BASE/run.sh#" \
    -e "s#__PATH__#$(dirname "$(node -p process.execPath)"):/usr/bin:/bin:/usr/sbin:/sbin#" \
    -e "s#__LOG__#$LOGDIR/launchd.log#" \
    "$here/$label.plist" >"$plist"

launchctl bootout "gui/$(id -u)/$label" 2>/dev/null || true
launchctl bootstrap "gui/$(id -u)" "$plist"
echo "등록했습니다. 로그: $LOGDIR"
