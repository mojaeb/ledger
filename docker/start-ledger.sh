#!/usr/bin/env bash
set -Eeuo pipefail

: "${POSTGRES_PASSWORD:?Set POSTGRES_PASSWORD}"
: "${JWT_SIGN_KEY:?Set JWT_SIGN_KEY}"
: "${ADMIN_PASSWORD:?Set ADMIN_PASSWORD}"

export DB_NAME="${POSTGRES_DB:-postgres}"
export DB_USER="${POSTGRES_USER:-postgres}"
export DB_PASSWORD="$POSTGRES_PASSWORD"

chown www-data:www-data /app/backups

postgres_pid=
app_pid=
proxy_pid=

cleanup() {
    trap - EXIT
    trap '' TERM INT
    if [[ -n "$proxy_pid" ]]; then kill -QUIT "$proxy_pid" 2>/dev/null || true; fi
    if [[ -n "$app_pid" ]]; then kill -TERM "$app_pid" 2>/dev/null || true; fi
    if [[ -n "$postgres_pid" ]]; then kill -INT "$postgres_pid" 2>/dev/null || true; fi
    wait
}
trap cleanup EXIT
trap 'exit 0' TERM INT

docker-entrypoint.sh postgres -c listen_addresses=127.0.0.1 &
postgres_pid=$!

for ((attempt = 0; attempt < 120; attempt++)); do
    if pg_isready -q -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME"; then
        break
    fi
    kill -0 "$postgres_pid"
    sleep 1
done
pg_isready -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME"

gosu www-data /app/goledger-db migrate &
app_pid=$!
wait "$app_pid"

gosu www-data /app/api-server &
app_pid=$!
nginx -g 'daemon off;' &
proxy_pid=$!

# Exit when any service stops so Docker can restart the complete stack.
wait -n "$postgres_pid" "$app_pid" "$proxy_pid" || exit $?
exit 1
