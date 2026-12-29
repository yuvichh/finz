# Finz

Personal finance for India: Safe-to-Spend, savings floors, bank check-ins, FDs/RDs, and a separate net-worth view for INR and USD holdings.

This is a monorepo:

- `backend/` — Go REST API built with [Huma v2](https://huma.rocks) (OpenAPI 3.1) plus an MCP server for AI agents
- `ios/` — Universal SwiftUI app for iOS 17+ and iPadOS 17+

All money is stored as integer minor units (paise for INR, cents for USD). Dates use `Asia/Kolkata`. Persistence is PostgreSQL, with [goose](https://github.com/pressly/goose) migrations and [sqlc](https://sqlc.dev) queries.

There is no direct bank link. Bank and cash balances are entered by you or updated with a check-in.

## Safe-to-Spend

```
Safe-to-Spend = sum(accounts with include_in_safe_to_spend) − current savings floor
```

Locked savings, FDs/RDs, brokerage cash, and credit-card statement bills stay out of that number. Changing the floor is a dated `floor_changes` event, never booked as income.

## Toolchain

Install [mise](https://mise.jdx.dev), then from the repo root:

```bash
mise install
```

`mise.toml` pins Go, sqlc, goose, and golangci-lint, and defines tasks for generate, migrate, test, lint, backup, restore, dev, build, and Docker.

## Run the backend

Start PostgreSQL (Docker Compose is the easiest path):

```bash
cp .env.example .env
docker compose up -d postgres
mise run migrate-up
mise run dev
```

Or run the API in Compose as well:

```bash
mise run docker-up
```

The server listens on `:8080`, or on `PORT` when a platform sets it.

| Surface | URL |
| --- | --- |
| Liveness | `GET /healthz` |
| Readiness | `GET /readyz` |
| OpenAPI 3.1 | `GET /openapi.json` |
| Docs | `GET /docs` |
| REST | `/v1/...` with `Authorization: Bearer <token>` |
| MCP | `POST /mcp` with the same bearer token |

Useful REST routes: `/v1/dashboard`, `/v1/accounts`, `/v1/transactions`, `/v1/checkins/preview`, `/v1/checkins`, `/v1/floor`, `/v1/affordability-check`, `/v1/commitments`, `/v1/savings-goals`, `/v1/savings-goals/{id}/contribute`, `/v1/deposits`, `/v1/deposits/{id}/close`, `/v1/holdings`, `/v1/fx-rates`, `/v1/net-worth`, `/v1/dev/seed`.

`POST /v1/transactions` accepts an optional `client_id`. Repeating the same `client_id` returns the original spend instead of creating a duplicate.

Broker sync, live quotes, and imports:

- Zerodha: `PUT /v1/brokers/zerodha/credentials`, `GET /v1/brokers/zerodha/login-url`, `POST /v1/brokers/zerodha/callback`, `POST /v1/brokers/zerodha/sync`
- INDmoney: `PUT /v1/brokers/indmoney/credentials`, `POST /v1/brokers/indmoney/sync`
- Vested: `POST /v1/brokers/vested/import`
- Market: `POST /v1/market/refresh`
- Imports: `POST /v1/imports/csv/preview`, `POST /v1/imports/csv/commit`, `POST /v1/imports/email-alert`
- Portfolio: `GET /v1/portfolio/breakdown`

Broker secrets are AES-GCM encrypted in PostgreSQL and never returned in API responses.

```bash
# Dashboard
curl -s http://127.0.0.1:8080/v1/dashboard -H "Authorization: Bearer dev-local-token"

# MCP tool list
curl -s http://127.0.0.1:8080/mcp \
  -H "Authorization: Bearer dev-local-token" \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}'
```

### MCP tools

`get_dashboard`, `get_safe_to_spend`, `add_transaction`, `update_transaction`, `list_transactions`, `preview_bank_checkin`, `commit_bank_checkin`, `update_savings_floor`, `check_affordability`, `get_net_worth`, `list_deposits`, `close_deposit`, `contribute_savings_goal`, `list_commitments`, `sync_broker`, `refresh_market_prices`, `import_email_alert`, `get_portfolio_breakdown`.

Point any Streamable HTTP MCP client at `http://127.0.0.1:8080/mcp` and send the bearer token.

### Database

```bash
mise run sqlc            # regenerate backend/internal/db from backend/db/queries
mise run migrate-up      # apply goose migrations
mise run migrate-down    # roll back the latest migration
mise run backup          # write finz.dump
mise run restore         # restore finz.dump
```

Migrations live in `backend/db/migrations` and are also embedded, so the API binary applies them on startup. Use `finz migrate up` or `finz migrate down` if you want to run them without the goose CLI.

See [docs/deployment.md](docs/deployment.md) for production env vars, HTTPS, MCP, and backup.

### Tests

Tests expect a real PostgreSQL instance (`DATABASE_URL`, default `postgres://finz:finz@127.0.0.1:5432/finz?sslmode=disable`). Each test gets an isolated schema.

```bash
mise run test
```

## Run the iOS / iPadOS app

1. Start the backend as above.
2. Open `ios/Finz.xcodeproj` in Xcode.
3. Choose an iPhone or iPad simulator and run **Finz**.
4. On first launch, enter the server URL and API token, then tap **Test connection**.

The Simulator can use `http://127.0.0.1:8080`. A physical device needs the hosted HTTPS URL. The token is stored in the Keychain.

If the server is unreachable, Finz shows an error or the last synced data with its time. Sample figures appear only after you choose demo data.

Install on your own iPhone or iPad from Xcode with your own signing team. The project does not hardcode a team. See [ios/README.md](ios/README.md).

Regenerate the Xcode project after editing `ios/project.yml`:

```bash
cd ios
xcodegen generate
```

Build from the command line:

```bash
cd ios
xcodebuild -project Finz.xcodeproj -scheme Finz \
  -destination 'platform=iOS Simulator,name=iPhone 17' \
  -configuration Debug build
```

iPhone uses a tab bar and Quick Add. iPad uses a `NavigationSplitView` sidebar with multi-column dashboard, deposit, and holdings layouts.

## Environment

| Variable | Purpose |
| --- | --- |
| `FINZ_ENV` | `development` (default) or `production` |
| `FINZ_ADDR` | Listen address, default `:8080` |
| `PORT` | Used when `FINZ_ADDR` is unset |
| `FINZ_API_TOKEN` | Bearer token. Required in production. Generated on first local run if unset |
| `FINZ_DATA_DIR` | Local token + secret-key directory, default `backend/data`. Unused for secrets in production |
| `DATABASE_URL` | PostgreSQL URL. Required in production |
| `FINZ_DEV` | Enables `POST /v1/dev/seed`. Off by default in production |
| `FINZ_SECRET_KEY` | Hex/passphrase for broker-secret encryption. Required in production |

## License

Finz is released under the [MIT License](LICENSE). Copyright (c) 2026 Yuvraj Biswal.
