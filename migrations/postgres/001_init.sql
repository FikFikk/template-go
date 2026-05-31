-- Skema awal contoh untuk PostgreSQL. Dijalankan otomatis oleh container
-- Postgres (lihat docker-compose.yml) atau jalankan manual:
--   psql -U appuser -d template_go -f migrations/postgres/001_init.sql

CREATE TABLE IF NOT EXISTS users (
    id         BIGSERIAL PRIMARY KEY,
    name       VARCHAR(255) NOT NULL,
    email      VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
