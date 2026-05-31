// Package service berisi business logic aplikasi, terpisah dari layer HTTP.
package service

import (
	"context"
	"strings"

	"template-go/internal/integration/ai"
)

// AIService membungkus provider AI dengan logika tambahan aplikasi.
type AIService struct {
	provider ai.Provider // Provider AI yang dipakai (bisa diganti vendor apa pun)
}

// NewAIService membuat AIService dengan provider tertentu.
func NewAIService(provider ai.Provider) *AIService {
	return &AIService{provider: provider}
}

// Ask mengirim satu pertanyaan sederhana dan mengembalikan jawaban teks.
// Contoh business logic: menambah system prompt default.
func (s *AIService) Ask(ctx context.Context, question string) (string, error) {
	resp, err := s.provider.Chat(ctx, ai.ChatRequest{
		Messages: []ai.Message{
			{Role: "system", Content: "Kamu asisten yang menjawab singkat dan jelas dalam Bahasa Indonesia."},
			{Role: "user", Content: strings.TrimSpace(question)},
		},
		Temperature: 0.7,
	})
	if err != nil {
		return "", err
	}
	return resp.Content, nil
}
