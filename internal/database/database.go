// Package database menangani koneksi ke database relasional memakai
// database/sql. Mendukung MySQL & PostgreSQL via DB_DRIVER, lengkap
// dengan connection pooling dan health check.
package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	// Driver di-import secara blank agar terdaftar ke database/sql.
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// Config menampung parameter koneksi & pooling database.
type Config struct {
	Driver          string        // "mysql" | "postgres"
	DSN             string        // Data Source Name (string koneksi)
	MaxOpenConns    int           // Maksimum koneksi terbuka
	MaxIdleConns    int           // Maksimum koneksi idle
	ConnMaxLifetime time.Duration // Umur maksimum sebuah koneksi
}

// DB membungkus *sql.DB agar mudah diperluas bila perlu.
type DB struct {
	*sql.DB
}

// New membuka koneksi database dan memverifikasinya dengan Ping.
func New(ctx context.Context, cfg Config) (*DB, error) {
	// pgx stdlib terdaftar dengan nama driver "pgx", jadi petakan "postgres".
	driver := cfg.Driver
	if driver == "postgres" || driver == "postgresql" {
		driver = "pgx"
	}

	db, err := sql.Open(driver, cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("gagal membuka koneksi database: %w", err)
	}

	// Konfigurasi pool dengan nilai default yang wajar bila tidak diisi.
	if cfg.MaxOpenConns <= 0 {
		cfg.MaxOpenConns = 25
	}
	if cfg.MaxIdleConns <= 0 {
		cfg.MaxIdleConns = 5
	}
	if cfg.ConnMaxLifetime <= 0 {
		cfg.ConnMaxLifetime = 5 * time.Minute
	}
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	// Verifikasi koneksi benar-benar hidup dengan timeout.
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("gagal ping database: %w", err)
	}

	return &DB{DB: db}, nil
}

// Health memeriksa kesehatan koneksi database (dipakai endpoint /health).
func (d *DB) Health(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return d.PingContext(ctx)
}
