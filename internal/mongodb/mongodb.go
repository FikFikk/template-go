// Package mongodb menangani koneksi ke MongoDB. Dipisah dari package
// database (yang khusus SQL via database/sql) karena MongoDB memakai
// driver & API sendiri. Bersifat OPSIONAL — hanya aktif bila MONGO_URI diisi.
package mongodb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

// Config menampung parameter koneksi MongoDB.
type Config struct {
	URI      string // Connection string (mongodb:// atau mongodb+srv://)
	Database string // Nama database default
}

// DB membungkus client & database MongoDB agar mudah dipakai repository.
type DB struct {
	client *mongo.Client
	db     *mongo.Database
}

// New membuka koneksi MongoDB dan memverifikasinya dengan Ping.
func New(ctx context.Context, cfg Config) (*DB, error) {
	if cfg.URI == "" {
		return nil, errors.New("MONGO_URI wajib diisi")
	}
	if cfg.Database == "" {
		return nil, errors.New("MONGO_DATABASE wajib diisi")
	}

	// Driver v2: Connect tidak lagi menerima context (hanya menyiapkan client).
	// Verifikasi koneksi nyata dilakukan lewat Ping di bawah.
	client, err := mongo.Connect(options.Client().ApplyURI(cfg.URI))
	if err != nil {
		return nil, fmt.Errorf("gagal konek mongodb: %w", err)
	}

	// Verifikasi koneksi benar-benar hidup ke primary node.
	pingCtx, cancelPing := context.WithTimeout(ctx, 5*time.Second)
	defer cancelPing()
	if err := client.Ping(pingCtx, readpref.Primary()); err != nil {
		// Tutup koneksi yang terlanjur dibuat agar tidak bocor.
		_ = client.Disconnect(context.Background())
		return nil, fmt.Errorf("gagal ping mongodb: %w", err)
	}

	return &DB{
		client: client,
		db:     client.Database(cfg.Database),
	}, nil
}

// Health memeriksa kesehatan koneksi (dipakai endpoint /health).
func (d *DB) Health(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return d.client.Ping(ctx, readpref.Primary())
}

// Collection mengembalikan handle koleksi pada database default.
func (d *DB) Collection(name string) *mongo.Collection {
	return d.db.Collection(name)
}

// Database mengembalikan handle database default bila perlu akses langsung.
func (d *DB) Database() *mongo.Database {
	return d.db
}

// Close menutup koneksi MongoDB (panggil saat shutdown).
func (d *DB) Close(ctx context.Context) error {
	return d.client.Disconnect(ctx)
}
