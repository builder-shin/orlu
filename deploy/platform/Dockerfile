# platform/(Mattermost 서버 + 웹앱)를 소스에서 빌드한다. 빌드 컨텍스트는 레포 루트.
# Team Edition으로 빌드한다: enterprise/sourceavailable 태그 없음 (라이선스, README 참고).

FROM node:24.11.1-bookworm AS webapp
WORKDIR /src/webapp
COPY platform/webapp/ ./
ENV NODE_OPTIONS=--max-old-space-size=6144
RUN npm ci --include=dev && npm run build

FROM golang:1.26.10-bookworm AS server
WORKDIR /src/server
COPY platform/server/ ./
# server/public 모듈을 프록시 버전이 아닌 레포 안의 소스로 쓰기 위해 필요 (Makefile의 setup-go-work와 같음)
RUN go work init . ./public
ARG RAILWAY_GIT_COMMIT_SHA=unknown
RUN go build -trimpath -tags production -o /out/bin/ \
      -ldflags "-X github.com/mattermost/mattermost/server/public/model.BuildNumber=orlu \
                -X github.com/mattermost/mattermost/server/public/model.BuildHash=${RAILWAY_GIT_COMMIT_SHA} \
                -X github.com/mattermost/mattermost/server/public/model.BuildEnterpriseReady=false" \
      ./cmd/mattermost ./cmd/mmctl

FROM debian:bookworm-slim
RUN apt-get update \
  && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends ca-certificates media-types tzdata \
  && rm -rf /var/lib/apt/lists/*
WORKDIR /mattermost
COPY --from=server /out/bin ./bin
COPY --from=server /src/server/fonts ./fonts
COPY --from=server /src/server/i18n ./i18n
COPY --from=server /src/server/templates ./templates
COPY --from=webapp /src/webapp/channels/dist ./client
RUN mkdir -p data logs config plugins client/plugins
ENV PATH="/mattermost/bin:${PATH}" \
    MM_SERVICESETTINGS_ENABLELOCALMODE=true
EXPOSE 8065
CMD ["mattermost"]
