// Package repository berisi akses data ke database, terpisah dari
// business logic. Pola repository memudahkan penggantian sumber data
// dan pengujian (lewat interface bila diperlukan).
package repository

import (
	"context"
	"database/sql"
	"fmt"

	"template-go/internal/database"
)

// User merepresentasikan satu baris pada tabel users.
type User struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// UserRepository menyediakan operasi data untuk entitas User.
type UserRepository struct {
	db *database.DB
}

// NewUserRepository membuat repository dengan dependency koneksi DB.
func NewUserRepository(db *database.DB) *UserRepository {
	return &UserRepository{db: db}
}

// FindByID mengambil satu user berdasarkan ID.
// Mengembalikan (nil, nil) bila data tidak ditemukan.
func (r *UserRepository) FindByID(ctx context.Context, id int64) (*User, error) {
	const query = `SELECT id, name, email FROM users WHERE id = ?`

	var u User
	// QueryRowContext + Scan; selalu gunakan parameter untuk cegah SQL injection.
	err := r.db.QueryRowContext(ctx, query, id).Scan(&u.ID, &u.Name, &u.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("gagal mengambil user: %w", err)
	}
	return &u, nil
}

// Create menyimpan user baru dan mengembalikan ID yang dihasilkan.
func (r *UserRepository) Create(ctx context.Context, name, email string) (int64, error) {
	const query = `INSERT INTO users (name, email) VALUES (?, ?)`

	res, err := r.db.ExecContext(ctx, query, name, email)
	if err != nil {
		return 0, fmt.Errorf("gagal membuat user: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("gagal membaca id user baru: %w", err)
	}
	return id, nil
}
