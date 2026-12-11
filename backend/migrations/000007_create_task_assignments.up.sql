CREATE TABLE task_assignments (
    id           BIGSERIAL PRIMARY KEY,
    task_id      BIGINT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    volunteer_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status       VARCHAR(12) NOT NULL DEFAULT 'invited'
                 CHECK (status IN ('invited', 'accepted', 'in_progress', 'done', 'declined')),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (task_id, volunteer_id)
);

CREATE INDEX idx_task_assignments_volunteer ON task_assignments (volunteer_id, status);
