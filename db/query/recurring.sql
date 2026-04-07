-- name: CreateRecurringTransaction :one
INSERT INTO recurring_transactions (
  user_id, type, amount, category, description, cron_expression, next_run_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7
) RETURNING *;

-- name: GetDueRecurringTransactions :many
SELECT * FROM recurring_transactions
WHERE next_run_at <= CURRENT_TIMESTAMP AND status = 'active';

-- name: UpdateNextRunAt :exec
UPDATE recurring_transactions
SET next_run_at = $2
WHERE id = $1;
