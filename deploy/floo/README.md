# Floo deployment

Use together with [deploy/README.md](../README.md). [Floo](https://getfloo.com)
runs production web apps for agents, with managed Postgres, sign-in, scheduled
jobs, file storage, secrets, and logs, all managed through its MCP server and
API. This path runs the GoReleaser all-in-one image (embedded web UI + API on
port **8888**, the same image as `docker-compose-online/`) on Floo hosting,
with Floo managed Postgres instead of the Compose MySQL container. No server,
Docker host, or Kubernetes cluster to operate.

## Prerequisites

- A Floo account and API key.
- An agent or MCP client connected to the Floo MCP server
  (`https://api.getfloo.com/mcp`, Streamable HTTP; OAuth, or
  `Authorization: Bearer <FLOO_KEY>`). See the
  [Floo MCP docs](https://getfloo.com/docs/guides/mcp). For clients that take
  a JSON config:

```json
{
  "mcpServers": {
    "floo": {
      "type": "streamable-http",
      "url": "https://api.getfloo.com/mcp",
      "headers": { "Authorization": "Bearer ${FLOO_KEY}" }
    }
  }
}
```

## Configure the app

The all-in-one image reads `config.docker.yaml` (see `Dockerfile.goreleaser`).
Start from `server/config.docker.yaml` and change only the database and secret
settings; everything else (including `system.embed-web-ui: true`,
`system.use-redis: false`, and `system.addr: 8888`) stays as shipped:

```yaml
jwt:
    signing-key: <strong random string, e.g. openssl rand -hex 32>

system:
    db-type: pgsql        # was: mysql
    embed-web-ui: true

pgsql:
    path: <Floo Postgres host>
    port: "5432"
    config: sslmode=require
    db-name: <Floo Postgres database>
    username: <Floo Postgres user>
    password: <Floo Postgres password>
    max-idle-conns: 10
    max-open-conns: 100
    log-mode: ""
    log-zap: false
```

`pgsql.path` is the host only: the server builds the DSN as
`host=<path> user=<username> password=<password> dbname=<db-name> port=<port> <config>`
(see `server/config/gorm_pgsql.go`), so put extra connection options such as
`sslmode` in `pgsql.config`, not in the host field. If you prefer the
first-run initialization flow, leave the `pgsql` fields blank and enter the
Floo Postgres credentials there instead of editing them by hand.

Keep the filled-in config out of git: it contains the JWT signing key and the
database password. Store both as Floo secrets and inject the config at deploy
time, the same way `docker-compose-online/` mounts
`config/config.compose-online.yaml` over the image's `config.docker.yaml`.

## Deploy

Ask your Floo-connected agent to:

1. Create an app from the all-in-one image
   `ghcr.io/lightningrag/lightningrag:latest` (or
   `docker.io/lightningrag/lightningrag:latest`), exposing port **8888**.
2. Provision a managed Postgres database for the app and put its host,
   database, user, and password into the config above (as secrets, not
   committed files).
3. Deploy with that config as `config.docker.yaml`, then check the app logs
   for a clean startup.

## Verify

Once deployed, the same checks as the Compose path apply on the app URL:

```bash
curl https://<your-app-url>/health
curl https://<your-app-url>/api/health
```

The web UI and API share the one port, so opening the app URL should load the
embedded UI directly, with no separate web container or Nginx.

## Differences vs. Compose

- **Database:** Floo managed Postgres via `system.db-type: pgsql` replaces the
  MySQL container; there is no `177.7.0.0/16` middleware subnet and no
  `.env`/`config.compose-online.yaml` pair to keep in sync.
- **Redis:** off by default in the shipped config (`system.use-redis: false`),
  so nothing extra is needed. Enable it only if you also provision a Redis
  endpoint and update the `redis` section.
- **Uploads:** `system.oss-type: local` writes to the container filesystem,
  which does not persist across redeploys. For production, switch `oss-type`
  to one of the object-storage backends already in the config (for example
  `aws-s3`, `cloudflare-r2`, or `minio`) and fill in that section.
- **TLS and domain:** handled by Floo for the app URL; there is no Ingress or
  Nginx to configure. Set `cors.whitelist` to your app origin for production,
  as with the Compose path.
