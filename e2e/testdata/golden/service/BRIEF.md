# Project brief

## Purpose

Demo purpose

## Layers

- base
- go
- go/service
- infra/postgres
- go/postgres
- web/islands

## Examples from go/postgres

- `db/migrations/00001_create_notes.sql`: sample notes migration
- `db/queries/notes.sql`: sample notes queries
- `internal/db/notes.sql.go`: sqlc output for the notes queries
- `internal/db/models.go`: sqlc models for the notes table

## Examples from web/islands

- `web/src/counter.tsx`: sample counter island
- `internal/web/index.gohtml`: sample page
- `internal/web/web.go`: keep the embed setup, drop the sample page
- `internal/web/web_test.go`: tests the sample page
- `DESIGN.md`: fill from the Purpose; don't delete
- `PRODUCT.md`: fill from the Purpose; don't delete

## Done when

- [ ] Every example above is replaced or deleted
- [ ] The Purpose is confirmed in CONTEXT.md
- [ ] BRIEF.md is deleted
- [ ] The pointer line is removed from AGENTS.md
