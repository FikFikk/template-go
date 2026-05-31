package mongodb

import (
	"context"
	"testing"
)

// TestNewValidation memastikan config wajib divalidasi sebelum konek.
// Tidak memerlukan server MongoDB yang berjalan.
func TestNewValidation(t *testing.T) {
	// URI kosong harus error.
	if _, err := New(context.Background(), Config{Database: "appdb"}); err == nil {
		t.Error("harus error bila MONGO_URI kosong")
	}
	// Database kosong harus error.
	if _, err := New(context.Background(), Config{URI: "mongodb://127.0.0.1:27017"}); err == nil {
		t.Error("harus error bila MONGO_DATABASE kosong")
	}
}
