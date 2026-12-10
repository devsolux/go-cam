FROM ghcr.io/goreleaser/goreleaser:v2.20.3 AS goreleaser

FROM golang:1.27.5-bookworm

RUN apt-get update \
    && apt-get install -y --no-install-recommends build-essential libcurl4-openssl-dev pkg-config \
    && rm -rf /var/lib/apt/lists/*

COPY --from=goreleaser /usr/bin/goreleaser /usr/local/bin/goreleaser

ENV CGO_ENABLED=1 GOOS=linux GOARCH=arm64 GOMODCACHE=/go/pkg/mod
WORKDIR /workspace
