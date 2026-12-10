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
ARG DEBIAN_MIRROR=https://deb.debian.org/debian
ARG DEBIAN_SECURITY_MIRROR=https://deb.debian.org/debian-security
RUN sed -i -E \
        -e "s|^URIs: https?://deb.debian.org/debian$|URIs: ${DEBIAN_MIRROR}|" \
        -e "s|^URIs: https?://deb.debian.org/debian-security$|URIs: ${DEBIAN_SECURITY_MIRROR}|" \
        /etc/apt/sources.list.d/debian.sources \
    && apt-get -o Acquire::Retries=2 -o Acquire::https::Timeout=15 -o Dir::Etc::sourceparts=- \
        -o Dir::Etc::sourcelist=/etc/apt/sources.list.d/debian.sources update --error-on=any \
    && apt-get -o Acquire::Retries=3 install -y --no-install-recommends nginx curl chromium fonts-noto-core \
    && rm -rf /var/lib/apt/lists/* \
    && rm /etc/nginx/sites-enabled/default \
    && install -d -o www-data -g www-data /app/logs /app/backups

WORKDIR /app
COPY --from=backend /out/ /app/
COPY --from=backend /src/data /app/data
COPY --from=frontend /src/dist /var/www/ledger
COPY docker/ledger.nginx.conf /etc/nginx/conf.d/ledger.conf
COPY --chmod=755 docker/start-ledger.sh docker/chromium-ledger.sh /usr/local/bin/

ENV PORT=8081 DB_ENGINE=postgres DB_HOST=127.0.0.1 DB_PORT=5432 \
    DB_SSL_MODE=disable IGNORE_AUTH=false BACKUP_DIR=/app/backups \
    INVOICE_PDF_BROWSER=/usr/local/bin/chromium-ledger.sh
EXPOSE 8080
STOPSIGNAL SIGTERM
HEALTHCHECK --interval=15s --timeout=5s --start-period=60s \
    CMD curl -fsS http://127.0.0.1:8080/ready || exit 1
ENTRYPOINT ["bash", "/usr/local/bin/start-ledger.sh"]
