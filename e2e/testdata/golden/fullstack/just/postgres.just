db-up:
    docker compose up -d --wait postgres

db-down:
    docker compose down

db-reset:
    docker compose down -v
    docker compose up -d --wait postgres
