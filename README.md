# Finz

Personal finance for India: Safe-to-Spend, savings floors, bank check-ins, FDs/RDs, and a separate net-worth view for INR and USD holdings.

This is a monorepo:

- `backend/` — Go REST API built with [Huma v2](https://huma.rocks) (OpenAPI 3.1) plus an MCP server for AI agents
- `ios/` — Universal SwiftUI app for iOS 17+ and iPadOS 17+

All money is stored as integer minor units (paise for INR, cents for USD). Dates use `Asia/Kolkata`. Persistence is PostgreSQL, with [goose](https://github.com/pressly/goose) migrations and [sqlc](https://sqlc.dev) queries.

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

`mise.toml` pins Go, sqlc, goose, and golangci-lint, and defines tasks for generate, migrate, test, dev, build, and Docker.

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

The server listens on `:8080`.

| Surface | URL |
| --- | --- |
| Health | `GET /healthz` |
| OpenAPI 3.1 | `GET /openapi.json` |
| Docs | `GET /docs` |
| REST | `/v1/...` with `Authorization: Bearer <token>` |
| MCP | `POST /mcp` with the same bearer token |

Useful REST routes: `/v1/dashboard`, `/v1/accounts`, `/v1/transactions`, `/v1/checkins/preview`, `/v1/checkins`, `/v1/floor`, `/v1/affordability-check`, `/v1/commitments`, `/v1/savings-goals`, `/v1/deposits`, `/v1/holdings`, `/v1/fx-rates`, `/v1/net-worth`, `/v1/dev/seed`.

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

`get_dashboard`, `get_safe_to_spend`, `add_transaction`, `update_transaction`, `list_transactions`, `preview_bank_checkin`, `commit_bank_checkin`, `update_savings_floor`, `check_affordability`, `get_net_worth`, `list_deposits`, `list_commitments`, `sync_broker`, `refresh_market_prices`, `import_email_alert`, `get_portfolio_breakdown`.

Point any Streamable HTTP MCP client at `http://127.0.0.1:8080/mcp` and send the bearer token.

### Database

```bash
mise run sqlc            # regenerate backend/internal/db from backend/db/queries
mise run migrate-up      # apply goose migrations
mise run migrate-down    # roll back the latest migration
```

Migrations live in `backend/db/migrations` and are also embedded, so the API binary applies them on startup. Use `finz migrate up` or `finz migrate down` if you want to run them without the goose CLI.

### Tests

Tests expect a real PostgreSQL instance (`DATABASE_URL`, default `postgres://finz:finz@127.0.0.1:5432/finz?sslmode=disable`). Each test gets an isolated schema.

```bash
mise run test
```

## Run the iOS / iPadOS app

1. Start the backend as above.
2. Open `ios/Finz.xcodeproj` in Xcode.
3. Choose an iPhone or iPad simulator and run **Finz**.

The Simulator defaults to `http://127.0.0.1:8080`. In **Settings**, paste the API token (`dev-local-token` if you set `FINZ_API_TOKEN`). If the backend is unreachable, the app falls back to mock preview data.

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
| `FINZ_ADDR` | Listen address, default `:8080` |
| `FINZ_API_TOKEN` | Bearer token. Generated on first run if unset |
| `FINZ_DATA_DIR` | Token + local secret-key directory, default `backend/data` |
| `DATABASE_URL` | PostgreSQL URL, default `postgres://finz:finz@127.0.0.1:5432/finz?sslmode=disable` |
| `FINZ_DEV=0` | Disable `POST /v1/dev/seed` |
| `FINZ_SECRET_KEY` | Optional hex/passphrase for broker-secret encryption. Otherwise `data/secret_key` is generated |

## License

Finz is released under the [MIT License](LICENSE). Copyright (c) 2026 Yuvraj Biswal.
