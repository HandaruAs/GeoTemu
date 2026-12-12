UPDATE task_assignments
SET status = 'declined'
WHERE status = 'released';

ALTER TABLE task_assignments
    DROP CONSTRAINT task_assignments_status_check;

ALTER TABLE task_assignments
    ADD CONSTRAINT task_assignments_status_check
    CHECK (status IN ('invited', 'accepted', 'in_progress', 'done', 'declined'));
