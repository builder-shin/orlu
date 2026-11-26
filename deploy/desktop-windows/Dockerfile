# 윈도우 데스크톱 설치 파일(NSIS)을 만들어 R2에 올리는 일회성 빌더. 빌드 컨텍스트는 레포 루트.
# 소스는 실행할 때 GitHub에서 받는다(build.sh). rcedit와 NSIS 제거 프로그램 생성에 wine이 필요하고,
# NSIS 설치 파일은 32비트 exe라 wine32(i386)도 넣는다.
FROM node:24.16.0-bookworm
RUN dpkg --add-architecture i386 \
  && apt-get update \
  && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends git wine wine64 wine32 \
  && rm -rf /var/lib/apt/lists/*
ENV WINEDEBUG=-all
COPY deploy/desktop-windows/build.sh /usr/local/bin/orlu-build-windows
WORKDIR /work
CMD ["bash", "/usr/local/bin/orlu-build-windows"]
