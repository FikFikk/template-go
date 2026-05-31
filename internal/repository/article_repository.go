package repository

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"template-go/internal/mongodb"
)

// Article adalah contoh dokumen pada koleksi MongoDB "articles".
// Tag bson menentukan nama field di MongoDB, tag json untuk response API.
type Article struct {
	ID    bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Title string        `bson:"title" json:"title"`
	Body  string        `bson:"body" json:"body"`
}

// ArticleRepository menyediakan operasi data untuk koleksi articles.
// Ini contoh pola repository untuk MongoDB (mirip UserRepository untuk SQL).
type ArticleRepository struct {
	coll *mongo.Collection
}

// NewArticleRepository membuat repository dengan dependency koneksi MongoDB.
func NewArticleRepository(db *mongodb.DB) *ArticleRepository {
	return &ArticleRepository{coll: db.Collection("articles")}
}

// FindByID mengambil satu artikel berdasarkan ObjectID (hex string).
// Mengembalikan (nil, nil) bila dokumen tidak ditemukan.
func (r *ArticleRepository) FindByID(ctx context.Context, id string) (*Article, error) {
	// Konversi string hex ke ObjectID; gagal berarti format id salah.
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("id artikel tidak valid: %w", err)
	}

	var a Article
	err = r.coll.FindOne(ctx, bson.M{"_id": oid}).Decode(&a)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, fmt.Errorf("gagal mengambil artikel: %w", err)
	}
	return &a, nil
}

// Create menyimpan artikel baru dan mengembalikan ID (hex) yang dihasilkan.
func (r *ArticleRepository) Create(ctx context.Context, title, body string) (string, error) {
	res, err := r.coll.InsertOne(ctx, Article{Title: title, Body: body})
	if err != nil {
		return "", fmt.Errorf("gagal membuat artikel: %w", err)
	}

	// InsertedID bertipe ObjectID untuk dokumen tanpa _id eksplisit.
	oid, ok := res.InsertedID.(bson.ObjectID)
	if !ok {
		return "", errors.New("gagal membaca id artikel baru")
	}
	return oid.Hex(), nil
}
