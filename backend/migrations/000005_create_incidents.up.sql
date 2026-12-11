CREATE TABLE incidents (
    id                   BIGSERIAL PRIMARY KEY,
    posko_id             BIGINT NOT NULL REFERENCES poskos(id) ON DELETE CASCADE,
    title                VARCHAR(150) NOT NULL,
    kind                 VARCHAR(30)  NOT NULL,
    notes                TEXT,
    -- rujukan opsional ke kejadian MAGMA; snapshot disimpan apa adanya
    magma_event_ref      VARCHAR(100),
    magma_event_snapshot JSONB,
    magma_fetched_at     TIMESTAMPTZ,
    status               VARCHAR(10) NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    created_by           BIGINT NOT NULL REFERENCES users(id),
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    closed_at            TIMESTAMPTZ,
    CHECK (status = 'open' OR closed_at IS NOT NULL)
);

CREATE INDEX idx_incidents_posko_status ON incidents (posko_id, status);
