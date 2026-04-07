-- name: CreateTransaction :one
INSERT INTO transactions (user_id, amount, category, description, txn_date, type)
VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: DeleteTransaction :exec
DELETE FROM transactions WHERE id = $1 AND user_id = $2;

-- name: GetLastTransaction :one
SELECT * FROM transactions WHERE user_id = $1 ORDER BY txn_date DESC, id DESC LIMIT 1;

-- name: UpdateTransaction :one
UPDATE transactions 
SET amount = $2, category = $3, description = $4, txn_date = $5, type = $6
WHERE id = $1 AND user_id = $7 RETURNING *;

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

-- name: GetReportAllTime :many
SELECT type, COALESCE(SUM(amount), 0)::BIGINT as total
FROM transactions
WHERE user_id = $1
GROUP BY type;

-- name: GetReportByDate :many
SELECT type, COALESCE(SUM(amount), 0)::BIGINT as total
FROM transactions
WHERE user_id = $1
  AND DATE(txn_date AT TIME ZONE 'Asia/Ho_Chi_Minh') = $2::date
GROUP BY type;

-- name: GetReportByMonth :many
SELECT type, COALESCE(SUM(amount), 0)::BIGINT as total
FROM transactions
WHERE user_id = $1
  AND EXTRACT(MONTH FROM txn_date AT TIME ZONE 'Asia/Ho_Chi_Minh') = $2::int
  AND EXTRACT(YEAR FROM txn_date AT TIME ZONE 'Asia/Ho_Chi_Minh') = $3::int
GROUP BY type;

-- name: GetTransactionsByDate :many
SELECT * FROM transactions
WHERE user_id = $1
  AND DATE(txn_date AT TIME ZONE 'Asia/Ho_Chi_Minh') = $2::date
ORDER BY txn_date DESC
LIMIT $3 OFFSET $4;

-- name: GetTransactionsByMonth :many
SELECT * FROM transactions
WHERE user_id = $1
  AND EXTRACT(MONTH FROM txn_date AT TIME ZONE 'Asia/Ho_Chi_Minh') = $2::int
  AND EXTRACT(YEAR FROM txn_date AT TIME ZONE 'Asia/Ho_Chi_Minh') = $3::int
ORDER BY txn_date DESC
LIMIT $4 OFFSET $5;

-- name: GetDailySummaryByMonth :many
SELECT DATE(txn_date AT TIME ZONE 'Asia/Ho_Chi_Minh')::date as txn_date, type, COALESCE(SUM(amount), 0)::BIGINT as total
FROM transactions
WHERE user_id = $1
  AND EXTRACT(MONTH FROM txn_date AT TIME ZONE 'Asia/Ho_Chi_Minh') = $2::int
  AND EXTRACT(YEAR FROM txn_date AT TIME ZONE 'Asia/Ho_Chi_Minh') = $3::int
GROUP BY DATE(txn_date AT TIME ZONE 'Asia/Ho_Chi_Minh'), type;
