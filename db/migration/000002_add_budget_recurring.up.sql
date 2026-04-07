ALTER TABLE users ADD COLUMN monthly_budget_limit BIGINT DEFAULT 0;
ALTER TABLE users ADD COLUMN alert_thresholds INTEGER[] DEFAULT ARRAY[80, 100]::INTEGER[];

CREATE TABLE recurring_transactions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
    type VARCHAR(50) NOT NULL,
    amount BIGINT NOT NULL,
    category VARCHAR(100) NOT NULL,
    description TEXT,
    cron_expression VARCHAR(50) NOT NULL,
    next_run_at TIMESTAMPTZ NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
