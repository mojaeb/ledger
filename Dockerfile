ARG BASE_IMAGE_REGISTRY=docker.io/library
ARG GO_BASE_IMAGE=${BASE_IMAGE_REGISTRY}/golang:1.27.4

FROM ${BASE_IMAGE_REGISTRY}/node:22-bookworm-slim AS frontend
WORKDIR /src
COPY react/package.json react/package-lock.json react/.npmrc ./
RUN npm ci
COPY react/index.html react/vite.config.js ./
COPY react/public ./public
COPY react/src ./src
RUN VITE_API=/v1/ npm run build

FROM ${GO_BASE_IMAGE} AS backend
WORKDIR /src
COPY goledger/go.mod goledger/go.sum ./
ARG GOPROXY="https://proxy.golang.org|direct"
ENV GOTOOLCHAIN=local GOPROXY=${GOPROXY}
RUN go mod download
COPY goledger/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/api-server . \
    && CGO_ENABLED=0 go build -trimpath -o /out/goledger-db ./cmd/db

FROM ${BASE_IMAGE_REGISTRY}/postgres:16-bookworm
COPY --from=backend /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
RUN install -d -o www-data -g www-data /app/logs /app/backups

WORKDIR /app
COPY --from=backend /out/ /app/
COPY --from=backend /src/data /app/data
COPY --from=frontend /src/dist /var/www/ledger
COPY --chmod=755 docker/start-web.sh /usr/local/bin/

ENV PORT=8080 DB_ENGINE=postgres DB_HOST=127.0.0.1 DB_PORT=5432 \
    DB_SSL_MODE=disable IGNORE_AUTH=false BACKUP_DIR=/app/backups \
    LEDGER_WEB_ROOT=/var/www/ledger
EXPOSE 8080
STOPSIGNAL SIGTERM
HEALTHCHECK --interval=15s --timeout=5s --start-period=60s \
    CMD bash -ec 'exec 3<>/dev/tcp/127.0.0.1/8080; printf "GET /ready HTTP/1.1\r\nHost: localhost\r\nConnection: close\r\n\r\n" >&3; read -r protocol status reason <&3; [[ "$status" == 200 ]]'
ENTRYPOINT ["bash", "/usr/local/bin/start-web.sh"]
