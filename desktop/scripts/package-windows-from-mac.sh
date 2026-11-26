#!/usr/bin/env bash
# 맥에서 윈도우 x64 zip을 만든다. 맥에는 윈도우 컴파일러가 없어 네이티브 모듈을 다시 컴파일하지 않는다.
# - registry-js: 공식 릴리스의 윈도우 바이너리를 받는다
# - windows-focus-assist: 윈도우용 바이너리가 없어 뺀다(집중 지원 확인은 꺼진 것으로 본다)
# - cf-prefs, macos-notification-state: 윈도우에서는 쓰지 않아 뺀다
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

for m in windows-focus-assist cf-prefs macos-notification-state; do
    rm -f "node_modules/$m/build/Release/"*.node
done
(cd node_modules/registry-js && ../.bin/prebuild-install --platform win32 --arch x64 -r napi --force)

npm run build-prod
npx electron-builder --win zip --x64 --publish=never -c.npmRebuild=false -c.win.signAndEditExecutable=false
