CREATE TABLE tasks (
    id             BIGSERIAL PRIMARY KEY,
    posko_id       BIGINT NOT NULL REFERENCES poskos(id) ON DELETE CASCADE,
    incident_id    BIGINT REFERENCES incidents(id) ON DELETE SET NULL,
    title          VARCHAR(200) NOT NULL,
    description    TEXT,
    needed_count   INT NOT NULL DEFAULT 1 CHECK (needed_count > 0),
    -- tujuan pengantaran (dipakai untuk peringatan dekat titik jalan rusak)
    dest_lat       DOUBLE PRECISION CHECK (dest_lat BETWEEN -90 AND 90),
    dest_lng       DOUBLE PRECISION CHECK (dest_lng BETWEEN -180 AND 180),
    -- rute pilihan koordinator: catatan teks dan garis GeoJSON
    route_note     TEXT,
    route_geometry JSONB,
    status         VARCHAR(12) NOT NULL DEFAULT 'open'
                   CHECK (status IN ('open', 'in_progress', 'done', 'cancelled')),
    created_by     BIGINT NOT NULL REFERENCES users(id),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK ((dest_lat IS NULL) = (dest_lng IS NULL))
);

CREATE INDEX idx_tasks_posko_status ON tasks (posko_id, status);
CREATE INDEX idx_tasks_incident_id ON tasks (incident_id);
