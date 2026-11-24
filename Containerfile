# syntax=docker/dockerfile:1
FROM scratch
ARG TARGETARCH
ADD dist/ucstat-linux-${TARGETARCH}.tar.xz /
ENTRYPOINT ["/ucstat"]
