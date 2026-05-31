package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestAnthropicProvider_Chat menguji AnthropicProvider memakai mock server
// yang meniru endpoint /messages, termasuk pemisahan system prompt.
func TestAnthropicProvider_Chat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verifikasi path & header khas Anthropic.
		if r.URL.Path != "/messages" {
			t.Errorf("path = %q, ingin /messages", r.URL.Path)
		}
		if got := r.Header.Get("x-api-key"); got != "ak-test" {
			t.Errorf("x-api-key = %q, ingin ak-test", got)
		}
		if got := r.Header.Get("anthropic-version"); got != "2023-06-01" {
			t.Errorf("anthropic-version = %q, ingin 2023-06-01", got)
		}

		// Verifikasi system prompt dipisah dari messages.
		var req anthropicRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("gagal decode request: %v", err)
		}
		if req.System != "kamu asisten" {
			t.Errorf("system = %q, ingin 'kamu asisten'", req.System)
		}
		if len(req.Messages) != 1 || req.Messages[0].Role != "user" {
			t.Errorf("messages tidak sesuai: %+v", req.Messages)
		}
		if req.MaxTokens == 0 {
			t.Error("max_tokens wajib terisi (default)")
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"model": "claude-3-5-haiku-20241022",
			"content": [{"type": "text", "text": "jawaban claude"}],
			"usage": {"input_tokens": 8, "output_tokens": 4}
		}`))
	}))
	defer srv.Close()

	p, err := NewAnthropic(AnthropicConfig{APIKey: "ak-test", BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("NewAnthropic error: %v", err)
	}

	resp, err := p.Chat(context.Background(), ChatRequest{
		Messages: []Message{
			{Role: "system", Content: "kamu asisten"},
			{Role: "user", Content: "halo"},
		},
	})
	if err != nil {
		t.Fatalf("Chat error: %v", err)
	}
	if resp.Content != "jawaban claude" {
		t.Errorf("Content = %q, ingin jawaban claude", resp.Content)
	}
	if resp.InputTokens != 8 || resp.OutputTokens != 4 {
		t.Errorf("token = %d/%d, ingin 8/4", resp.InputTokens, resp.OutputTokens)
	}
}

// TestNewAnthropic_RequiresAPIKey memastikan API key wajib.
func TestNewAnthropic_RequiresAPIKey(t *testing.T) {
	if _, err := NewAnthropic(AnthropicConfig{}); err == nil {
		t.Fatal("seharusnya error saat API key kosong")
	}
}
