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

The database server is PostgreSQL 16. Install client tools (`pg_dump`, `pg_restore`, and `psql`) on the machine that can reach the database.

Use client tools whose major version is 16, or newer than the server. A newer `pg_dump` can dump PostgreSQL 16. Distro packages can be newer than the server: Ubuntu 26.04's `postgresql-client` is 18, and a raw `pg_restore` from that package into PostgreSQL 16 fails with `unrecognized configuration parameter "transaction_timeout"`. `finz restore` avoids that by converting the dump to SQL, skipping `SET` commands for settings the target server does not have, and applying the rest with `psql`. Prefer the tools in the Finz image (`postgresql16-client`), which match the documented server.

`pg_dump` older than the server is not supported.

```bash
# From a checkout, or inside the running container if those tools are present
finz backup finz.dump
finz restore finz.dump
```

Dump command:

```bash
pg_dump --format=custom --no-owner --no-acl --file finz.dump "$DATABASE_URL"
```

Restore with `finz restore`, not a bare `pg_restore` into PostgreSQL 16 when the client is newer than 16.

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

The image applies goose migrations on startup. The filesystem can be ephemeral. The process listens on `PORT` when the host sets it, otherwise `:8080`. The image includes `pg_dump`, `pg_restore`, and `psql` so backup and restore can run from the container.

## What you still provide

- A container host and a PostgreSQL database
- `DATABASE_URL`, `FINZ_API_TOKEN`, and `FINZ_SECRET_KEY`
- HTTPS in front of the API
- Broker API keys, only if you want Zerodha, INDmoney, or Vested sync
