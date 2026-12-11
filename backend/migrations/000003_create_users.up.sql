CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    posko_id      BIGINT NOT NULL REFERENCES poskos(id) ON DELETE CASCADE,
    name          VARCHAR(100) NOT NULL,
    email         VARCHAR(150) NOT NULL,
    phone         VARCHAR(30),
    password_hash VARCHAR(255) NOT NULL,
    role          VARCHAR(12) NOT NULL CHECK (role IN ('coordinator', 'volunteer')),
    status        VARCHAR(10) NOT NULL DEFAULT 'pending'
                  CHECK (status IN ('pending', 'verified', 'rejected')),
    -- keahlian yang diisi relawan saat mendaftar, dan peran yang ditetapkan koordinator
    skill         VARCHAR(30)
                  CHECK (skill IN ('logistics', 'field_assessment', 'medical', 'kitchen')),
    assigned_role VARCHAR(30)
                  CHECK (assigned_role IN ('logistics', 'field_assessment', 'medical', 'kitchen')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- email unik tanpa membedakan huruf besar/kecil
CREATE UNIQUE INDEX uq_users_email ON users (lower(email));
-- satu koordinator per posko
CREATE UNIQUE INDEX uq_users_one_coordinator_per_posko ON users (posko_id) WHERE role = 'coordinator';
CREATE INDEX idx_users_posko_role_status ON users (posko_id, role, status);
