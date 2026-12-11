CREATE TABLE poskos (
    id                 BIGSERIAL PRIMARY KEY,
    area_id            BIGINT NOT NULL REFERENCES areas(id),
    name               VARCHAR(150) NOT NULL,
    address            VARCHAR(255) NOT NULL,
    phone              VARCHAR(30)  NOT NULL,
    lat                DOUBLE PRECISION NOT NULL CHECK (lat BETWEEN -90 AND 90),
    lng                DOUBLE PRECISION NOT NULL CHECK (lng BETWEEN -180 AND 180),
    operational_status VARCHAR(10) NOT NULL DEFAULT 'open'
                       CHECK (operational_status IN ('open', 'closed')),
    stock_note         VARCHAR(255),
    join_token         VARCHAR(64) NOT NULL UNIQUE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_poskos_area_id ON poskos(area_id);
