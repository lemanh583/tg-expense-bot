-- name: CreateTransaction :one
INSERT INTO transactions (user_id, amount, category, description, txn_date, type)
VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP, $5) RETURNING *;

-- name: DeleteTransaction :exec
DELETE FROM transactions WHERE id = $1 AND user_id = $2;

-- name: GetReportToday :many
SELECT type, COALESCE(SUM(amount), 0)::BIGINT as total
FROM transactions
WHERE user_id = $1
  AND DATE(txn_date AT TIME ZONE 'Asia/Ho_Chi_Minh') = DATE(CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Ho_Chi_Minh')
GROUP BY type;

-- name: GetReportThisMonth :many
SELECT type, COALESCE(SUM(amount), 0)::BIGINT as total
FROM transactions
WHERE user_id = $1
  AND EXTRACT(MONTH FROM txn_date AT TIME ZONE 'Asia/Ho_Chi_Minh') = EXTRACT(MONTH FROM CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Ho_Chi_Minh')
  AND EXTRACT(YEAR FROM txn_date AT TIME ZONE 'Asia/Ho_Chi_Minh') = EXTRACT(YEAR FROM CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Ho_Chi_Minh')
GROUP BY type;
