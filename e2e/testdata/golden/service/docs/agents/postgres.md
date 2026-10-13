# Postgres

Load the `postgres-best-practices` skill before writing SQL.

## Commands

- `just db-up` starts Postgres 17 from `compose.yaml` and waits for its healthcheck.
- `just db-down` stops it, `just db-reset` also drops the data volume.

## Config

- `DATABASE_URL` is the only connection setting. `.env.example` holds the local default.
