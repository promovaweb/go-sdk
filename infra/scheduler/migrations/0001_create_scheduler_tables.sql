CREATE TABLE IF NOT EXISTS scheduler_executions (
    run_id TEXT PRIMARY KEY,
    task_name TEXT NOT NULL,
    expression TEXT NOT NULL,
    status TEXT NOT NULL,
    started_at TIMESTAMP NOT NULL,
    finished_at TIMESTAMP,
    duration_ns BIGINT NOT NULL DEFAULT 0,
    attempt INTEGER NOT NULL DEFAULT 1,
    error TEXT NOT NULL DEFAULT '',
    output TEXT NOT NULL DEFAULT '',
    next_run_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_scheduler_executions_task_started
    ON scheduler_executions (task_name, started_at DESC);

CREATE INDEX IF NOT EXISTS idx_scheduler_executions_status
    ON scheduler_executions (status);
