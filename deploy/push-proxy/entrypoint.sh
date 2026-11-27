#!/bin/sh
# 비밀값은 레포에 두지 않는다. Railway 변수를 시작할 때 파일로 쓴다.
set -eu
: "${FCM_SERVICE_ACCOUNT_JSON:?FCM_SERVICE_ACCOUNT_JSON is not set}"
umask 077
printf '%s' "$FCM_SERVICE_ACCOUNT_JSON" > /tmp/fcm.json

# iOS(APNs)는 APNS_AUTH_KEY(.p8 내용)와 APNS_KEY_ID가 둘 다 있을 때만 켜진다.
# 없으면 push-proxy가 apple_rn 초기화 실패를 로그로 남기고 Android만 보낸다.
if [ -n "${APNS_AUTH_KEY:-}" ] && [ -n "${APNS_KEY_ID:-}" ]; then
  printf '%s\n' "$APNS_AUTH_KEY" > /tmp/apns.p8
  key_id=$APNS_KEY_ID
else
  key_id=
fi
case "$key_id" in *[!A-Za-z0-9]*) echo "APNS_KEY_ID must be alphanumeric" >&2; exit 1 ;; esac
sed "s/__APNS_KEY_ID__/$key_id/" /orlu/config/orlu-push-proxy.json > /tmp/orlu-push-proxy.json

exec /orlu/bin/orlu-push-proxy -config /tmp/orlu-push-proxy.json
