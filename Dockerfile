# syntax=docker/dockerfile:1.7

########################################
# Base stage with dependencies & source
########################################
FROM golang:1.25 AS base
WORKDIR /app

ENV CGO_ENABLED=1 \
    GO111MODULE=on

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download

COPY . .

########################################
# Test stage (runs go test ./...)
########################################
FROM base AS tester
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go test -v ./...

########################################
# Build stage
########################################
FROM base AS builder
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -o /app/bin/shipsnpacks ./cmd/server

########################################
# Runtime stage
########################################
FROM debian:bookworm-slim AS runner
WORKDIR /srv/app

RUN apt-get update && \
    apt-get install -y --no-install-recommends ca-certificates && \
    rm -rf /var/lib/apt/lists/*

COPY --from=builder /app/bin/shipsnpacks /usr/local/bin/shipsnpacks
COPY --from=builder /app/web /srv/app/web
COPY --from=builder /app/docs /srv/app/docs
COPY README.md /srv/app/README.md

RUN mkdir -p /srv/app/data

ENV PORT=8080 \
    DATABASE_PATH=/srv/app/data/app.db

EXPOSE 8080

CMD ["shipsnpacks"]
