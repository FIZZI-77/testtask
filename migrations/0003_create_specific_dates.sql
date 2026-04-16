CREATE TABLE IF NOT EXISTS schedule_specific_dates (
    id BIGSERIAL PRIMARY KEY,
    schedule_id BIGINT NOT NULL REFERENCES schedules(id) ON DELETE CASCADE,
    run_date DATE NOT NULL,
    UNIQUE (schedule_id, run_date)
);