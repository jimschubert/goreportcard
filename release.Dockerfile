# Grading runs the Go toolchain and lint tools, so the image needs both at runtime.
FROM golang:1.27-alpine

RUN apk add --no-cache git \
    && adduser -D -u 65532 nonroot \
    && mkdir -p /app /data \
    && chown nonroot:nonroot /app /data

# Everything below runs as nonroot so the module and build caches stay writable.
USER nonroot
WORKDIR /app

# Install the lint tools at the versions pinned in go.mod.
COPY go.mod go.sum ./
RUN go install tool && go clean -cache -modcache

ARG APP_NAME
ARG TARGETPLATFORM
COPY ${TARGETPLATFORM}/${APP_NAME} /usr/local/bin/goreportcard

ENV GRC_DATABASE_PATH=/data
EXPOSE 8000
ENTRYPOINT ["/usr/local/bin/goreportcard"]
