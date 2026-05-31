# Skema awal contoh untuk MySQL. Dijalankan otomatis oleh container MySQL
# (lihat docker-compose.yml) atau jalankan manual:
#   mysql -u root -p template_go < migrations/mysql/001_init.sql

CREATE TABLE IF NOT EXISTS users (
    id    BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    name  VARCHAR(255)    NOT NULL,
    email VARCHAR(255)    NOT NULL,
    created_at TIMESTAMP   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_users_email (email)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;
