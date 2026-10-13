goose := "go run github.com/pressly/goose/v3/cmd/goose@v3.26.0"
sqlc := "go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0"

migrate-up:
    {{goose}} -dir db/migrations postgres "$DATABASE_URL" up

migrate-down:
    {{goose}} -dir db/migrations postgres "$DATABASE_URL" down

migrate-new name:
    {{goose}} -dir db/migrations create {{name}} sql

sqlc:
    {{sqlc}} generate

sqlc-check: sqlc
    test -z "$(git status --porcelain internal/db)"
