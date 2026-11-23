FROM --platform=${TARGETPLATFORM} ubuntu:noble-20250529 AS builder
ARG TARGETARCH

# Setting bash as our shell, and enabling pipefail option
SHELL ["/bin/bash", "-o", "pipefail", "-c"]

# Copying tarball
WORKDIR /orlu-push-proxy
COPY dist/orlu-push-proxy-linux-${TARGETARCH}.tar.gz /orlu-push-proxy-linux.tar.gz
RUN tar -xf /orlu-push-proxy-linux.tar.gz --strip-components=1  -C /orlu-push-proxy

FROM --platform=${TARGETPLATFORM} ubuntu:noble-20250529

# Install needed packages and indirect dependencies
# hadolint ignore=DL3008
RUN apt-get update \
  && DEBIAN_FRONTEND=noninteractive apt-get install --no-install-recommends -y \
  ca-certificates \
  libffi-dev \
  netcat-openbsd \
  tzdata \
  && rm -rf /var/lib/apt/lists/*

# Coyping needed files from previous stage
COPY --from=builder /orlu-push-proxy/ /orlu-push-proxy/
COPY docker/entrypoint /usr/local/bin/

RUN chown -R nobody:nogroup /orlu-push-proxy

USER nobody
WORKDIR /orlu-push-proxy
ENV PUSH_PROXY=/orlu-push-proxy/bin/orlu-push-proxy

EXPOSE 8066
VOLUME ["/orlu-push-proxy/config", "/orlu-push-proxy/certs"]

ENTRYPOINT ["/usr/local/bin/entrypoint"]
