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

RUN apk add --no-cache git build-base \
    && adduser -D -u 65532 nonroot

ENV GOTOOLCHAIN=auto

COPY --from=tools /out/ /usr/local/bin/
COPY ${TARGETPLATFORM}/${APP_NAME} /usr/local/bin/goreportcard-cli

# mount the project to grade here, e.g. docker run -v "$PWD:/src" ...
USER nonroot
WORKDIR /src

ENTRYPOINT ["/usr/local/bin/goreportcard-cli"]
