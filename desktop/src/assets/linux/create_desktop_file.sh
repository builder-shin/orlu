#!/bin/sh
set -e

WORKING_DIR=$(pwd)
THIS_PATH=$(readlink -f "$0")
cd "$(dirname "$THIS_PATH")"
FULL_PATH=$(pwd)
cd "$WORKING_DIR"

cat <<EOS > com.Orlu.Desktop.desktop
[Desktop Entry]
Name=orlu
Comment=orlu Desktop application for Linux
Exec="${FULL_PATH}/com.Orlu.Desktop" %U
Terminal=false
Type=Application
MimeType=x-scheme-handler/mattermost
Icon="${FULL_PATH}/app_icon.png"
Categories=Network;InstantMessaging;
StartupWMClass=com.Orlu.Desktop
EOS

chmod +x com.Orlu.Desktop.desktop
