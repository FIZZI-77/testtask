CREATE TABLE IF NOT EXISTS schedules (
    id BIGSERIAL PRIMARY KEY,
    parent_task_id BIGINT NOT NULL UNIQUE REFERENCES tasks(id) ON DELETE CASCADE,

    type TEXT NOT NULL,
    start_date DATE,
    end_date DATE,
    interval_days INT,
    day_of_month INT,
    parity TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()

);