package service

import (
	"context"
	"errors"
	"testing"

	"template-go/internal/integration/ai"
)

// fakeProvider adalah implementasi ai.Provider palsu untuk testing,
// sehingga service bisa diuji tanpa memanggil API eksternal sungguhan.
type fakeProvider struct {
	reply string
	err   error
	got   ai.ChatRequest // Menyimpan request terakhir untuk asersi
}

func (f *fakeProvider) Name() string { return "fake" }

func (f *fakeProvider) Chat(_ context.Context, req ai.ChatRequest) (*ai.ChatResponse, error) {
	f.got = req
	if f.err != nil {
		return nil, f.err
	}
	return &ai.ChatResponse{Content: f.reply}, nil
}

// TestAIService_Ask_Success memastikan service mengembalikan jawaban provider
// dan menyisipkan system prompt.
func TestAIService_Ask_Success(t *testing.T) {
	fake := &fakeProvider{reply: "halo dunia"}
	svc := NewAIService(fake)

	answer, err := svc.Ask(context.Background(), "  apa kabar?  ")
	if err != nil {
		t.Fatalf("Ask error: %v", err)
	}
	if answer != "halo dunia" {
		t.Errorf("answer = %q, ingin halo dunia", answer)
	}

	// Pastikan ada system prompt + user message yang sudah di-trim.
	if len(fake.got.Messages) != 2 {
		t.Fatalf("jumlah messages = %d, ingin 2", len(fake.got.Messages))
	}
	if fake.got.Messages[0].Role != "system" {
		t.Errorf("message[0].Role = %q, ingin system", fake.got.Messages[0].Role)
	}
	if fake.got.Messages[1].Content != "apa kabar?" {
		t.Errorf("user content = %q, ingin 'apa kabar?' (ter-trim)", fake.got.Messages[1].Content)
	}
}

// TestAIService_Ask_Error memastikan error provider diteruskan.
func TestAIService_Ask_Error(t *testing.T) {
	fake := &fakeProvider{err: errors.New("provider down")}
	svc := NewAIService(fake)

	if _, err := svc.Ask(context.Background(), "x"); err == nil {
		t.Fatal("seharusnya error diteruskan dari provider")
	}
}
