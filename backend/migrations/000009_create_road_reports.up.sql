CREATE TABLE road_reports (
    id                BIGSERIAL PRIMARY KEY,
    posko_id          BIGINT NOT NULL REFERENCES poskos(id) ON DELETE CASCADE,
    incident_id       BIGINT REFERENCES incidents(id) ON DELETE SET NULL,
    access_route_id   BIGINT REFERENCES access_routes(id) ON DELETE SET NULL,
    reporter_id       BIGINT NOT NULL REFERENCES users(id),
    location_name     VARCHAR(200) NOT NULL,
    lat               DOUBLE PRECISION NOT NULL CHECK (lat BETWEEN -90 AND 90),
    lng               DOUBLE PRECISION NOT NULL CHECK (lng BETWEEN -180 AND 180),
    -- tingkat kerusakan yang dipilih relawan
    severity          VARCHAR(10) NOT NULL CHECK (severity IN ('light', 'moderate', 'severed')),
    description       TEXT,
    photo_path        VARCHAR(255),
    -- alur verifikasi koordinator
    status            VARCHAR(10) NOT NULL DEFAULT 'pending'
                      CHECK (status IN ('pending', 'verified', 'rejected')),
    verified_by       BIGINT REFERENCES users(id),
    verified_at       TIMESTAMPTZ,
    -- status kondisi titik setelah terverifikasi, beserta waktu pembaruannya
    repair_status     VARCHAR(12) NOT NULL DEFAULT 'damaged'
                      CHECK (repair_status IN ('damaged', 'under_repair', 'passable')),
    status_updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (status = 'pending' OR (verified_by IS NOT NULL AND verified_at IS NOT NULL))
);

CREATE INDEX idx_road_reports_posko_status ON road_reports (posko_id, status);
CREATE INDEX idx_road_reports_verified_coords ON road_reports (lat, lng) WHERE status = 'verified';
