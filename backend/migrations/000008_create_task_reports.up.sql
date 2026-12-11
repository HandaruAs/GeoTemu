CREATE TABLE task_reports (
    id            BIGSERIAL PRIMARY KEY,
    assignment_id BIGINT NOT NULL UNIQUE REFERENCES task_assignments(id) ON DELETE CASCADE,
    result_status VARCHAR(10) NOT NULL CHECK (result_status IN ('completed', 'partial', 'failed')),
    notes         TEXT,
    quantity      INT CHECK (quantity >= 0),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
