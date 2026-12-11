-- Wilayah referensi (untuk filter dan pusat peta). Bukan dasar hak akses.
CREATE TABLE areas (
    id          BIGSERIAL PRIMARY KEY,
    slug        VARCHAR(50)  NOT NULL UNIQUE,
    name        VARCHAR(150) NOT NULL,
    center_lat  DOUBLE PRECISION NOT NULL CHECK (center_lat BETWEEN -90 AND 90),
    center_lng  DOUBLE PRECISION NOT NULL CHECK (center_lng BETWEEN -180 AND 180),
    zoom        SMALLINT NOT NULL DEFAULT 12 CHECK (zoom BETWEEN 1 AND 20),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO areas (slug, name, center_lat, center_lng, zoom) VALUES
    ('raung',  'Kawasan Gunung Raung - Jember/Bondowoso', -8.125,  113.98,   12),
    ('semeru', 'Kawasan Gunung Semeru - Lumajang',        -8.1077, 112.9223, 12);
