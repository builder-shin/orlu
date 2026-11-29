# push-proxy를 소스에서 빌드한다. 빌드 컨텍스트는 레포 루트.
# Android(FCM)는 항상, iOS(APNs)는 APNS_* 변수가 있을 때만 켠다(entrypoint.sh).
# push-proxy/go.mod가 ../platform/server/public을 replace로 쓰므로 같은 상대 위치로 복사한다.

FROM golang:1.26.10-bookworm AS build
COPY platform/server/public/ /src/platform/server/public/
COPY push-proxy/ /src/push-proxy/
WORKDIR /src/push-proxy
RUN CGO_ENABLED=0 go build -trimpath -o /out/orlu-push-proxy .

FROM debian:bookworm-slim
RUN apt-get update \
  && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends ca-certificates \
  && rm -rf /var/lib/apt/lists/*
WORKDIR /orlu
COPY --from=build /out/orlu-push-proxy ./bin/
COPY deploy/push-proxy/orlu-push-proxy.json ./config/
EXPOSE 8066
COPY deploy/push-proxy/entrypoint.sh ./bin/
CMD ["/orlu/bin/entrypoint.sh"]
