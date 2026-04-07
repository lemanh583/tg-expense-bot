-- name: UpdateUserBudget :one
UPDATE users
SET monthly_budget_limit = $2, alert_thresholds = $3
WHERE telegram_id = $1 RETURNING *;
