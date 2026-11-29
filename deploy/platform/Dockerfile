# platform/(Orlu 서버 + 웹앱)를 소스에서 빌드한다. 빌드 컨텍스트는 레포 루트.
# Team Edition으로 빌드한다: enterprise/sourceavailable 태그 없음 (라이선스, README 참고).

FROM node:24.11.1-bookworm AS webapp
# channels/package.json이 file:../../../desktop/api-types를 쓰므로 레포 구조 그대로 둔다.
WORKDIR /src/platform/webapp
COPY platform/webapp/ ./
COPY desktop/api-types/ /src/desktop/api-types/
ENV NODE_OPTIONS=--max-old-space-size=6144
RUN npm ci --include=dev && npm run build

FROM golang:1.26.10-bookworm AS server
WORKDIR /src/server
COPY platform/server/ ./
ARG RAILWAY_GIT_COMMIT_SHA=unknown
# server/public은 go.mod의 replace로 레포 안 소스를 쓴다. cmd/mattermost 폴더 이름은 그대로 두고 실행 파일 이름만 orlu로 바꾼다.
RUN go build -trimpath -tags production -o /out/bin/ \
      -ldflags "-X github.com/builder-shin/orlu/platform/server/public/model.BuildNumber=orlu \
                -X github.com/builder-shin/orlu/platform/server/public/model.BuildHash=${RAILWAY_GIT_COMMIT_SHA} \
                -X github.com/builder-shin/orlu/platform/server/public/model.BuildEnterpriseReady=false" \
      ./cmd/mattermost ./cmd/mmctl \
  && mv /out/bin/mattermost /out/bin/orlu

FROM debian:bookworm-slim
RUN apt-get update \
  && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends ca-certificates media-types tzdata \
  && rm -rf /var/lib/apt/lists/*
WORKDIR /orlu
COPY --from=server /out/bin ./bin
COPY --from=server /src/server/fonts ./fonts
COPY --from=server /src/server/i18n ./i18n
COPY --from=server /src/server/templates ./templates
COPY --from=webapp /src/platform/webapp/channels/dist ./client
# 업로드 파일은 Railway 버킷에 있다(README "배포"). data는 버킷으로 옮기기 전 파일이 남은 볼륨(/mattermost/data)을 가리킨다.
RUN mkdir -p logs config plugins client/plugins /mattermost/data \
  && ln -s /mattermost/data data
ENV PATH="/orlu/bin:${PATH}" \
    MM_SERVICESETTINGS_ENABLELOCALMODE=true
EXPOSE 8065
CMD ["orlu"]
