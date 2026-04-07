DROP TABLE IF EXISTS recurring_transactions;
ALTER TABLE users DROP COLUMN IF EXISTS monthly_budget_limit;
ALTER TABLE users DROP COLUMN IF EXISTS alert_thresholds;
