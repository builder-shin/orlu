#!/usr/bin/env bash
# 윈도우 컴파일러 없이(맥, 리눅스) 윈도우 x64 빌드를 만들 때 네이티브 모듈을 준비한다. 백업은 부르는 쪽이 한다.
# - registry-js: 공식 릴리스의 윈도우 바이너리를 받는다
# - windows-focus-assist: 윈도우용 바이너리가 없어 뺀다(집중 지원 확인은 꺼진 것으로 본다)
# - cf-prefs, macos-notification-state: 윈도우에서는 쓰지 않아 뺀다
set -euo pipefail
cd "$(dirname "$0")/../.."

for m in windows-focus-assist cf-prefs macos-notification-state; do
    rm -f "node_modules/$m/build/Release/"*.node
done
(cd node_modules/registry-js && ../.bin/prebuild-install --platform win32 --arch x64 -r napi --force)

if [ "$(head -c 2 node_modules/registry-js/build/Release/registry.node)" != MZ ]; then
    echo "registry-js 윈도우 바이너리를 받지 못했습니다." >&2
    exit 1
fi
