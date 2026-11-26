#!/usr/bin/env bash
# 맥에서 윈도우 x64 zip을 만든다. 맥에는 윈도우 컴파일러가 없어 네이티브 모듈을 다시 컴파일하지 않는다.
# - 네이티브 모듈 준비는 scripts/autoupdate/prepare-windows-natives.sh가 한다
# - exe 아이콘·버전 정보는 wine이 있어야 넣을 수 있어 건너뛴다(창 아이콘은 baseWindow.ts가 지정)
# 끝나면 맥용 바이너리를 되돌려 맥 개발 환경은 그대로 둔다.
set -euo pipefail
cd "$(dirname "$0")/.."

if [ "$(uname)" != Darwin ]; then
    echo "macOS 전용입니다. 윈도우에서는 npm run package:windows-zip을 쓰세요." >&2
    exit 1
fi

mods=(registry-js windows-focus-assist cf-prefs macos-notification-state)
backup=$(mktemp -d)
restore() {
    for m in "${mods[@]}"; do
        [ -d "$backup/$m" ] || continue
        rm -rf "node_modules/$m/build/Release"
        cp -R "$backup/$m" "node_modules/$m/build/Release"
    done
    rm -rf "$backup"
}
trap restore EXIT

for m in "${mods[@]}"; do
    cp -R "node_modules/$m/build/Release" "$backup/$m"
done

bash scripts/autoupdate/prepare-windows-natives.sh

npm run build-prod
npx electron-builder --win zip --x64 --publish=never -c.npmRebuild=false -c.win.signAndEditExecutable=false
