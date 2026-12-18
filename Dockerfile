# syntax=docker/dockerfile:1

FROM node:24-alpine AS web-builder
WORKDIR /src/web
RUN npm install -g pnpm@12.29.0
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

FROM golang:1.26.11-alpine AS server-builder
WORKDIR /src/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
RUN rm -rf internal/webui/dist && mkdir -p internal/webui/dist
COPY --from=web-builder /src/web/dist/. ./internal/webui/dist/
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/englea ./cmd/englea

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g 10001 englea \
    && adduser -S -D -H -u 10001 -G englea englea \
    && mkdir -p /data \
    && chown -R englea:englea /data

COPY --from=server-builder /out/englea /usr/local/bin/englea

USER englea
ENV ENGLEA_ADDR=0.0.0.0:20808 \
    ENGLEA_DB=/data/englea.db
EXPOSE 20808
VOLUME ["/data"]

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -q -O /dev/null http://127.0.0.1:20808/api/decks || exit 1

ENTRYPOINT ["/usr/local/bin/englea"]
