#!/usr/bin/env bash
# 맥 빌더를 launchd에서 내린다. 복제본과 설정은 지우지 않는다.
set -euo pipefail

label=com.beginbuddy.orlu-desktop-builder
launchctl bootout "gui/$(id -u)/$label" 2>/dev/null || true
rm -f "$HOME/Library/LaunchAgents/$label.plist"
echo "내렸습니다. 복제본과 설정은 남아 있습니다: ${ORLU_BUILDER_BASE:-$HOME/Library/Application Support/orlu-desktop-builder}"
