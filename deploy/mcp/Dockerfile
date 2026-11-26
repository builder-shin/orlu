# orlu MCP 서버를 소스에서 빌드한다. 빌드 컨텍스트는 레포 루트.
# mcp/go.mod가 ../platform/server/public을 replace로 쓰므로 같은 상대 위치로 복사한다.

FROM golang:1.26.10-bookworm AS build
COPY platform/server/public/ /src/platform/server/public/
COPY mcp/ /src/mcp/
WORKDIR /src/mcp
RUN CGO_ENABLED=0 go build -trimpath -o /out/orlu-mcp .

FROM debian:bookworm-slim
RUN apt-get update \
  && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends ca-certificates \
  && rm -rf /var/lib/apt/lists/*
WORKDIR /orlu
COPY --from=build /out/orlu-mcp ./bin/
EXPOSE 8080
CMD ["/orlu/bin/orlu-mcp"]
