FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS tools

WORKDIR /src

COPY go.mod go.sum ./
# this caches the module download across layers (shared for multi-arch builds),
# and must be before the ARG TARGET* variables
RUN go mod download

ARG TARGETOS
ARG TARGETARCH

ENV CGO_ENABLED=0

# TODO: keep golint/staticcheck if they are ever enabled in internal/check/check.go
RUN GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -ldflags="-s -w" -trimpath -o /out/ tool \
    && rm /out/golint /out/staticcheck

# Grading runs the Go toolchain and lint tools, so the image needs both at runtime.
FROM golang:1.27-alpine

ARG APP_NAME
ARG TARGETPLATFORM

ENV GRC_DATABASE_PATH=/data 
ENV GOPROXY=https://proxy.golang.org

RUN adduser -D -u 65532 nonroot \
    && mkdir -p /app /data \
    && chown nonroot:nonroot /app /data

USER nonroot
WORKDIR /app

COPY --from=tools /out/ /usr/local/bin/
COPY ${TARGETPLATFORM}/${APP_NAME} /usr/local/bin/goreportcard

EXPOSE 8000
ENTRYPOINT ["/usr/local/bin/goreportcard"]
