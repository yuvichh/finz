# Deploy Finz

This guide is provider-neutral. Pick any host that can run a container and reach PostgreSQL. Finz does not choose or create a hosting account for you.

The API is a single owner service. Put it behind HTTPS. Do not expose PostgreSQL to the public internet.

## Required environment

| Variable | Production | Notes |
| --- | --- | --- |
| `FINZ_ENV` | `production` | The Docker image defaults to production |
| `DATABASE_URL` | required | `postgres://` or `postgresql://` URL |
| `FINZ_API_TOKEN` | required | Long random bearer token. Default development tokens are rejected |
| `FINZ_SECRET_KEY` | required | 32-byte hex or a long passphrase. Used to encrypt broker secrets |
| `PORT` | optional | Honoured when `FINZ_ADDR` is unset |
| `FINZ_ADDR` | optional | Listen address, default `:8080` |
| `FINZ_DEV` | optional | Dev seed stays off unless you set `1` |

Production startup fails if `DATABASE_URL`, `FINZ_API_TOKEN`, or `FINZ_SECRET_KEY` is missing. The process does not write a new token or encryption key to disk, so a restart on an ephemeral filesystem keeps the same credentials.

Keep `FINZ_SECRET_KEY` stable. If it changes, previously stored broker secrets cannot be decrypted.

## HTTPS

Terminate TLS on the host, a reverse proxy, or the platform load balancer. Point the iOS app at the public `https://` URL.

`GET /healthz` is liveness. `GET /readyz` checks PostgreSQL.

REST lives under `/v1/...` with `Authorization: Bearer <token>`. Failed authentication is rate limited.

## MCP client

Point a Streamable HTTP MCP client at `https://<your-host>/mcp` and send the same bearer token.

```bash
curl -s https://<your-host>/mcp \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}'
```

## Backup and restore

Install PostgreSQL client tools (`pg_dump`, `pg_restore`) on the machine that can reach the database.

```bash
# From a checkout, or inside the running container if those tools are present
finz backup finz.dump
finz restore finz.dump
```

Equivalent commands:

```bash
pg_dump --format=custom --no-owner --no-acl --file finz.dump "$DATABASE_URL"
pg_restore --clean --if-exists --no-owner --no-acl --dbname "$DATABASE_URL" finz.dump
```

Store dumps encrypted and off the app host. After restore, start the API with the same `FINZ_SECRET_KEY` that was used when broker credentials were saved.

The backend test `TestDumpAndRestoreRoundTrip` dumps a database, wipes accounts and secrets, restores, and checks that balances and encrypted broker credentials come back.

## Container

```bash
docker build -t finz-api ./backend
docker run --rm -p 8080:8080 \
  -e FINZ_ENV=production \
  -e DATABASE_URL="$DATABASE_URL" \
  -e FINZ_API_TOKEN="$FINZ_API_TOKEN" \
  -e FINZ_SECRET_KEY="$FINZ_SECRET_KEY" \
  finz-api
```

The image applies goose migrations on startup. The filesystem can be ephemeral. The process listens on `PORT` when the host sets it, otherwise `:8080`. The image includes `pg_dump` and `pg_restore` so backup and restore can run from the container.

## What you still provide

- A container host and a PostgreSQL database
- `DATABASE_URL`, `FINZ_API_TOKEN`, and `FINZ_SECRET_KEY`
- HTTPS in front of the API
- Broker API keys, only if you want Zerodha, INDmoney, or Vested sync
