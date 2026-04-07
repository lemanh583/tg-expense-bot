-- name: CreateUser :one
INSERT INTO users (
  telegram_id, username
) VALUES (
  $1, $2
)
ON CONFLICT (telegram_id) DO NOTHING
RETURNING *;

-- name: GetUser :one
SELECT * FROM users
WHERE telegram_id = $1 LIMIT 1;
