-- Jalur akses menuju posko (garis GeoJSON).
CREATE TABLE access_routes (
    id          BIGSERIAL PRIMARY KEY,
    posko_id    BIGINT NOT NULL REFERENCES poskos(id) ON DELETE CASCADE,
    name        VARCHAR(150) NOT NULL,
    description TEXT,
    geometry    JSONB NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_access_routes_posko_id ON access_routes(posko_id);
