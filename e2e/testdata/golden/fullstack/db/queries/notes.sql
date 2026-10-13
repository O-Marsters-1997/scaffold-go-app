-- name: CreateNote :one
INSERT INTO notes (body) VALUES ($1) RETURNING *;

-- name: GetNote :one
SELECT * FROM notes WHERE id = $1;
