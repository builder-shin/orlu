# push-proxy를 소스에서 빌드한다. 빌드 컨텍스트는 레포 루트.
# Android(FCM)만 켠다. iOS(APNs)는 설정이 비어 있어 시작할 때 건너뛴다.

FROM golang:1.26.10-bookworm AS build
WORKDIR /src
COPY push-proxy/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/orlu-push-proxy .

FROM debian:bookworm-slim
RUN apt-get update \
  && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends ca-certificates \
  && rm -rf /var/lib/apt/lists/*
WORKDIR /orlu
COPY --from=build /out/orlu-push-proxy ./bin/
COPY deploy/push-proxy/orlu-push-proxy.json ./config/
EXPOSE 8066
# 서비스 계정 키는 레포에 두지 않는다. Railway 변수 FCM_SERVICE_ACCOUNT_JSON을 시작할 때 파일로 쓴다.
CMD ["sh", "-c", ": \"${FCM_SERVICE_ACCOUNT_JSON:?FCM_SERVICE_ACCOUNT_JSON is not set}\"; umask 077; printf '%s' \"$FCM_SERVICE_ACCOUNT_JSON\" > /tmp/fcm.json; exec /orlu/bin/orlu-push-proxy -config /orlu/config/orlu-push-proxy.json"]
