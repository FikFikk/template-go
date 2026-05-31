package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestOpenAIProvider_Chat menguji OpenAIProvider memakai mock server
// yang meniru endpoint /chat/completions.
func TestOpenAIProvider_Chat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verifikasi path & auth Bearer.
		if r.URL.Path != "/chat/completions" {
			t.Errorf("path = %q, ingin /chat/completions", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer sk-test" {
			t.Errorf("Authorization = %q, ingin Bearer sk-test", got)
		}

		// Verifikasi payload memuat model & messages.
		var req chatCompletionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("gagal decode request: %v", err)
		}
		if req.Model != "gpt-4o-mini" {
			t.Errorf("model = %q, ingin gpt-4o-mini", req.Model)
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"model": "gpt-4o-mini",
			"choices": [{"message": {"role": "assistant", "content": "jawaban tes"}}],
			"usage": {"prompt_tokens": 10, "completion_tokens": 5}
		}`))
	}))
	defer srv.Close()

	p, err := NewOpenAI(OpenAIConfig{APIKey: "sk-test", BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("NewOpenAI error: %v", err)
	}

	resp, err := p.Chat(context.Background(), ChatRequest{
		Messages: []Message{{Role: "user", Content: "halo"}},
	})
	if err != nil {
		t.Fatalf("Chat error: %v", err)
	}
	if resp.Content != "jawaban tes" {
		t.Errorf("Content = %q, ingin jawaban tes", resp.Content)
	}
	if resp.InputTokens != 10 || resp.OutputTokens != 5 {
		t.Errorf("token = %d/%d, ingin 10/5", resp.InputTokens, resp.OutputTokens)
	}
}

// TestOpenAIProvider_EmptyChoices memastikan error saat choices kosong.
func TestOpenAIProvider_EmptyChoices(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"model":"x","choices":[]}`))
	}))
	defer srv.Close()

	p, _ := NewOpenAI(OpenAIConfig{APIKey: "sk-test", BaseURL: srv.URL})
	if _, err := p.Chat(context.Background(), ChatRequest{}); err == nil {
		t.Fatal("seharusnya error saat choices kosong")
	}
}

// TestNewOpenAI_RequiresAPIKey memastikan API key wajib.
func TestNewOpenAI_RequiresAPIKey(t *testing.T) {
	if _, err := NewOpenAI(OpenAIConfig{}); err == nil {
		t.Fatal("seharusnya error saat API key kosong")
	}
}
