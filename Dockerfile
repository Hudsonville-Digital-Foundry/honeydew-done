# syntax=docker/dockerfile:1

FROM node:22-bookworm-slim AS assets
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

# One static binary with the migrations and views compiled in.
FROM golang:1.27-bookworm AS server
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /usr/local/bin/honeydew .

FROM debian:bookworm-slim
WORKDIR /app
COPY --from=server /usr/local/bin/honeydew /usr/local/bin/honeydew
COPY --from=assets /app/public ./public
COPY docker/entrypoint.sh /usr/local/bin/entrypoint
COPY .env.example ./.env
RUN mkdir -p storage/app storage/logs && chmod +x /usr/local/bin/entrypoint

ENV APP_NAME="Honeydew 2" APP_ENV=production APP_DEBUG=false SERVER_HOST=0.0.0.0 SERVER_PORT=8000
VOLUME /app/storage/app
EXPOSE 8000
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s \
    CMD ["bash", "-c", "exec 3<>/dev/tcp/127.0.0.1/8000 && printf 'GET /up HTTP/1.0\\r\\n\\r\\n' >&3 && head -1 <&3 | grep -q ' 200 '"]
ENTRYPOINT ["entrypoint"]
