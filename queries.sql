-- queries.sql

-- name: CreateUser :execresult
INSERT INTO users (username, email)
VALUES (?, ?);

-- name: GetUserByID :one
SELECT *
FROM users
WHERE id = ?;

-- name: GetUsersByUsername :many
SELECT *
FROM users
WHERE username = ?;
