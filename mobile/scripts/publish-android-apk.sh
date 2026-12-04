#!/usr/bin/env bash
# 안드로이드 APK를 R2 android/에 올리고 latest.json을 바꿔, 앱 설정의 "업데이트 확인"이 새 버전을 찾게 한다.
# 쓰기: scripts/publish-android-apk.sh <release APK 경로>
# R2 엔드포인트·버킷은 ~/.orlu-desktop-builder/config.env, 키는 키체인 orlu-desktop-builder에서 읽는다(데스크톱 맥 빌더와 같다).
set -euo pipefail

apk=${1:?"사용법: $0 <release APK 경로>"}
base_url=https://updates.beginbuddy.com/android

aapt2=$(ls -d "${ANDROID_HOME:-$HOME/Library/Android/sdk}"/build-tools/*/aapt2 | sort -V | tail -1)
badging=$("$aapt2" dump badging "$apk" | sed -n 1p)
package=$(sed -n "s/^package: name='\([^']*\)'.*/\1/p" <<<"$badging")
code=$(sed -n "s/.*versionCode='\([0-9]*\)'.*/\1/p" <<<"$badging")
name=$(sed -n "s/.*versionName='\([^']*\)'.*/\1/p" <<<"$badging")
if [[ $package != com.orlu.rnbeta || -z $code || -z $name ]]; then
    echo "orlu APK가 아닙니다: $badging" >&2
    exit 1
fi

file="orlu-$name-$code.apk"
url="$base_url/$file"

# 같은 이름의 APK를 덮어쓰면 이미 받은 사람과 다른 파일이 같은 주소에 놓인다
if curl -fsI "$url" >/dev/null; then
    echo "$url 이 이미 있습니다. versionCode를 올려 다시 빌드하세요." >&2
    exit 1
fi

# shellcheck source=/dev/null
source "$HOME/.orlu-desktop-builder/config.env"
AWS_ACCESS_KEY_ID=$(security find-generic-password -s orlu-desktop-builder -a r2-access-key-id -w)
AWS_SECRET_ACCESS_KEY=$(security find-generic-password -s orlu-desktop-builder -a r2-secret-access-key -w)
export AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY
r2() {
    aws s3 cp "$@" --endpoint-url "$ORLU_R2_ENDPOINT" --region auto --only-show-errors
}

r2 "$apk" "s3://$ORLU_R2_BUCKET/android/$file" --content-type application/vnd.android.package-archive
local_sha=$(shasum -a 256 "$apk" | cut -d' ' -f1)
remote_sha=$(curl -fsSL "$url?t=$(date +%s)" | shasum -a 256 | cut -d' ' -f1)
if [[ $local_sha != "$remote_sha" ]]; then
    echo "공개 주소의 APK 해시가 원본과 다릅니다. latest.json은 바꾸지 않았습니다." >&2
    exit 1
fi

# APK가 공개 주소에서 온전히 받아지는 걸 확인한 뒤에만 앱에 알린다
printf '{"versionCode":%d,"versionName":"%s","url":"%s"}\n' "$code" "$name" "$url" |
    r2 - "s3://$ORLU_R2_BUCKET/android/latest.json" --content-type application/json --cache-control no-cache
echo "게시함: $name ($code) $url"
curl -fsS "$base_url/latest.json?t=$(date +%s)"
