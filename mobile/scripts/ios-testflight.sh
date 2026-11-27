#!/usr/bin/env bash
# iOS 앱을 아카이브해서 App Store Connect(TestFlight)에 올린다.
# 처음 설정과 변수 설명은 docs/mobile-ios-testflight.md를 본다.
set -euo pipefail

cd "$(dirname "$0")/../ios"

# 같은 앱 버전 안에서 빌드 번호는 매번 커져야 한다. 시각을 쓰면 겹치지 않는다.
BUILD_NUMBER="${BUILD_NUMBER:-$(date +%Y%m%d%H%M)}"
OUT="build/testflight/$BUILD_NUMBER"
mkdir -p "$OUT"

# API 키를 주면 그 키로, 안 주면 Xcode(설정 → Accounts)에 로그인된 Apple 계정으로 서명하고 올린다.
AUTH=(-allowProvisioningUpdates)
if [ -n "${ASC_KEY_PATH:-}" ]; then
  : "${ASC_KEY_ID:?ASC_KEY_PATH를 쓰면 ASC_KEY_ID도 넣는다}" "${ASC_ISSUER_ID:?ASC_KEY_PATH를 쓰면 ASC_ISSUER_ID도 넣는다}"
  AUTH+=(-authenticationKeyPath "$ASC_KEY_PATH" -authenticationKeyID "$ASC_KEY_ID" -authenticationKeyIssuerID "$ASC_ISSUER_ID")
fi

xcodebuild archive \
  -workspace Orlu.xcworkspace \
  -scheme Orlu \
  -configuration Release \
  -destination generic/platform=iOS \
  -archivePath "$OUT/Orlu.xcarchive" \
  CURRENT_PROJECT_VERSION="$BUILD_NUMBER" \
  "${AUTH[@]}"

cat > "$OUT/ExportOptions.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>method</key>
	<string>app-store-connect</string>
	<key>destination</key>
	<string>upload</string>
	<key>teamID</key>
	<string>34R3YQTSH8</string>
	<key>signingStyle</key>
	<string>automatic</string>
	<key>manageAppVersionAndBuildNumber</key>
	<false/>
</dict>
</plist>
PLIST

xcodebuild -exportArchive \
  -archivePath "$OUT/Orlu.xcarchive" \
  -exportPath "$OUT/export" \
  -exportOptionsPlist "$OUT/ExportOptions.plist" \
  "${AUTH[@]}"

echo "App Store Connect에 올렸다: 빌드 $BUILD_NUMBER. 처리가 끝나면 TestFlight에 나타난다."
