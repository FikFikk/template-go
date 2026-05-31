// Package ai mendefinisikan abstraksi untuk integrasi ke model AI/LLM.
// Interface Provider memungkinkan penggantian vendor (OpenAI, Anthropic,
// model lokal, dll) tanpa mengubah kode pemanggil.
package ai

import "context"

// Message adalah satu pesan dalam percakapan.
type Message struct {
	Role    string `json:"role"`    // "system" | "user" | "assistant"
	Content string `json:"content"` // Isi pesan
}

// ChatRequest adalah permintaan chat completion.
type ChatRequest struct {
	Messages    []Message // Riwayat percakapan
	Model       string    // Override model (opsional, kosong = default provider)
	Temperature float64   // Kreativitas jawaban (0.0 - 2.0)
	MaxTokens   int       // Batas token output (0 = default provider)
}

// ChatResponse adalah hasil chat completion.
type ChatResponse struct {
	Content      string // Teks jawaban model
	Model        string // Model yang dipakai
	InputTokens  int    // Jumlah token input
	OutputTokens int    // Jumlah token output
}

// Provider adalah kontrak yang harus dipenuhi setiap penyedia AI.
// Tambah implementasi baru cukup dengan memenuhi interface ini.
type Provider interface {
	// Chat mengirim percakapan dan mengembalikan jawaban model.
	Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error)
	// Name mengembalikan nama provider untuk logging.
	Name() string
}
