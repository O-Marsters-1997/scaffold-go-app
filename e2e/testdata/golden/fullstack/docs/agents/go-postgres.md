# Go and Postgres

Load the `postgres-best-practices` skill before writing SQL and `schema-change` before changing the schema.

## Commands

- `just db-up`, then export `DATABASE_URL` from `.env.example`.
- `just migrate-up`, `just migrate-down`, `just migrate-new <name>` run goose from `db/migrations`.
- `just sqlc` regenerates `internal/db` from the migrations; `just sqlc-check` fails when it is stale.

## Rules

- The migrations are the only schema source. There is no separate `schema.sql`.
- Never edit `internal/db` by hand.
- Tests that need a database call `dbtest.New(t)`, which migrates a fresh database per test.
