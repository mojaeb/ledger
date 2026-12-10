# GoLedger API

GoLedger is a multi-tenant accounting API written in Go. The backend uses PostgreSQL, Echo, and a mixed GORM v1/v2 data layer.

## Requirements

- Go 1.27.4 (the CI workflow pins this toolchain)
- PostgreSQL 12 or a compatible PostgreSQL server
- Redis is optional for local development; the API logs and continues without the Redis Casbin watcher
- The formatted invoice PDF endpoint uses headless Chromium. Set `INVOICE_PDF_BROWSER` to the browser executable or put Chromium, Chrome or Edge on `PATH`. Provide a system font with Persian glyphs for headless rendering.

## Local setup

1. Copy `.env.example` to `.env` and set database credentials and any authentication settings required by your environment. Do not put real secrets in source control.
2. Start PostgreSQL. The Compose file at `build/docker-compose.yml` also defines the legacy application stack; copy `build/.env.example` to `build/.env` and fill in the required PostgreSQL and MinIO values before using it.
3. Apply schema migrations and seed data when appropriate:

   ```powershell
   go run ./cmd/db migrate
   go run ./cmd/db seed
   ```

4. Start the API:

   ```powershell
   go run ./api-server.go
   ```

Build the API and migration CLI into a small runtime image with:

```powershell
make image
```

The image contains both `/app/api-server` and `/app/goledger-db`; it does not embed local `.env` files or credentials.

For a local development stack, copy `.env.example` to `.env`, set a non-empty `DB_PASSWORD`, then run `make dev` (or the equivalent Compose command):

```powershell
docker compose -f docker-compose.dev.yml up --build
```

This development-only Compose file is intended to run PostgreSQL, apply migrations and seed on API startup, and bind both services to localhost. Authentication is disabled only for this local development stack. Docker image, Compose, environment configuration, and Docker-based integration tests are scheduled for validation in phase 15; this setup has not yet been verified end to end.

The default API port is `8080`. `GET /health` is a liveness check. `GET /ready` checks database connectivity and returns `503` while the API is not ready. `GET /version` returns build metadata. Swagger UI is served at `/swagger/index.html`.

## Development checks

```powershell
go test ./...
go build ./...
```

Regenerate Swagger after changing controller annotations:

```powershell
go run github.com/swaggo/swag/cmd/swag@v1.8.12 init -g api-server.go -o docs --parseDependency --parseDepth 2
```

The GitLab pipeline in `.gitlab-ci.yml` runs Swagger drift detection, the `go vet` printf analyzer, tests, and a package build. A full `go vet ./...` currently reports legacy malformed struct tags and unreachable code; those findings are tracked as technical debt. A GitHub Actions workflow is also present for mirrored repositories. Unit tests cover journal balance validation, but posting behavior from invoice, payment, cheque, and inventory flows still needs accounting and database integration coverage.

## Architecture notes

- `goledger-api/` contains the HTTP API and middleware.
- `goledger-core/` contains tenant, accounting, inventory, and invoice models and services.
- `docs/adr/` records decisions on monetary precision and the staged GORM transition.
- GORM v1 and v2 coexist. Do not remove either dependency until model callbacks and service behavior have been migrated and covered.
- Existing monetary columns still use `float64`; converting persisted values requires a separately reviewed, versioned migration and reconciliation.
