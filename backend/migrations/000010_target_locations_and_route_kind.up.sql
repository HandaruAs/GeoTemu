-- Langkah 6: jenis jalur (utama/alternatif) dan lokasi sasaran penyaluran bantuan.
ALTER TABLE access_routes
    ADD COLUMN kind VARCHAR(12) NOT NULL DEFAULT 'alternative'
    CHECK (kind IN ('main', 'alternative'));

CREATE TABLE target_locations (
    id         BIGSERIAL PRIMARY KEY,
    posko_id   BIGINT NOT NULL REFERENCES poskos(id) ON DELETE CASCADE,
    name       VARCHAR(150) NOT NULL,
    notes      VARCHAR(500),
    lat        DOUBLE PRECISION NOT NULL CHECK (lat BETWEEN -90 AND 90),
    lng        DOUBLE PRECISION NOT NULL CHECK (lng BETWEEN -180 AND 180),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_target_locations_posko_id ON target_locations(posko_id);
