# DarikCloud (Go)

Go rewrite of `darikcloud-web` (ASP.NET Core 3.1).

## Stack

- Echo (HTTP)
- GORM + SQLite
- JWT cookie auth for admin UI
- Bearer JWT for `/api/*`

## Run

```bash
cd darikcloud
go mod tidy
go run .
```

Open http://127.0.0.1:8080

Login: `admin` / `admin123`

## Env

| Var | Default |
|-----|---------|
| PORT | 8080 |
| DATABASE_PATH | app.db |
| JWT_SECRET | darikcloud-dev-secret-change-me |
| ADMIN_USER | admin |
| ADMIN_PASS | admin123 |
| CLOUD_LEDGER_API | http://127.0.0.1:9693 |
| STATIC_DIR | ../darikcloud-web/wwwroot |

## API (same as C#)

- `GET /api/Businesses/by-user?username=...`
- `GET/POST/PUT/DELETE /api/Businesses`
- `GET /api/identity?filter=...`

## Next features (done)

- Accept **goledger JWT** (`GOLEDGER_JWT_SECRET`, default `goledger-dev-secret`)
- Auto-import from `../darikcloud-web/app.db` when destination has no businesses
- Manual: `go run . -migrate-legacy`
- Demo business + member `iman`
- Client portal: `/client`

## Login

| User | Password | Area |
|------|----------|------|
| admin | admin123 | `/admin` |
| iman | iman123 | `/client` |
