# syntax=docker/dockerfile:1
# Containerized static build for ucstat (no CGO). Final image is scratch.
FROM golang AS builder

RUN apt-get update && apt-get install -y --no-install-recommends \
    zip \
    xz-utils \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /src

ARG BRANCH=""
ARG COMMIT=""
ARG COMMIT_TIME=""
ARG PRIOR=""
ARG VERSION=""
ARG OUTPUT_DIR=/artifacts

ENV VERSION=${VERSION}
ENV BRANCH=${BRANCH}
ENV COMMIT=${COMMIT}
ENV COMMIT_TIME=${COMMIT_TIME}
ENV PRIOR=${PRIOR}
ENV OUTPUT_DIR=${OUTPUT_DIR}
ENV CGO_ENABLED=0

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN ./tools/container-build

FROM scratch
COPY --from=builder /artifacts/bin/ucstat /ucstat
ENTRYPOINT ["/ucstat"]
