---
name: schema-change
description: Change the database schema in demo. Use when adding or altering a table, column, index or query.
---

# Schema change

1. Load `postgres-best-practices`.
2. `just migrate-new <name>` and write the goose Up and Down.
3. Edit or add queries in `db/queries/`.
4. `just sqlc` and commit the regenerated `internal/db`.
5. `just db-up`, then `just test`.
