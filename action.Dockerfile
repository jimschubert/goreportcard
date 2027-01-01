FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS tools

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

ARG TARGETOS
ARG TARGETARCH

ENV CGO_ENABLED=0

RUN GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -ldflags="-s -w" -trimpath -o /out/ tool

# Grading runs the Go toolchain and lint tools, so the image needs both at runtime.
FROM golang:1.27-alpine

ARG APP_NAME
ARG TARGETPLATFORM

# git and build-base allow checking projects with direct or cgo dependencies
RUN apk add --no-cache git build-base

# allow the graded project's go.mod to request a newer toolchain
ENV GOTOOLCHAIN=auto

COPY --from=tools /out/ /usr/local/bin/
COPY ${TARGETPLATFORM}/${APP_NAME} /usr/local/bin/goreportcard-action

# GitHub Actions requires root to write to the workspace and runner files, so no USER here.
# https://docs.github.com/en/actions/reference/workflows-and-actions/dockerfile-support#user
ENTRYPOINT ["/usr/local/bin/goreportcard-action"]
