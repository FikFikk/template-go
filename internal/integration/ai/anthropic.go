package ai

import (
	"context"
	"errors"
	"fmt"

	"template-go/internal/integration/httpclient"
)

// AnthropicProvider adalah implementasi Provider untuk Claude (Anthropic).
type AnthropicProvider struct {
	client       *httpclient.Client // HTTP client dengan API key eksternal
	defaultModel string             // Model default bila request tidak menentukan
}

// AnthropicConfig menampung konfigurasi pembuatan provider.
type AnthropicConfig struct {
	APIKey       string // API key dari Anthropic (WAJIB)
	BaseURL      string // Base URL API, default "https://api.anthropic.com/v1"
	DefaultModel string // Model default, mis. "claude-3-5-haiku-20241022"
	Version      string // Header anthropic-version, default "2023-06-01"
}

// NewAnthropic membuat provider Anthropic.
func NewAnthropic(cfg AnthropicConfig) (*AnthropicProvider, error) {
	// API key eksternal wajib ada.
	if cfg.APIKey == "" {
		return nil, errors.New("API key Anthropic wajib diisi")
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.anthropic.com/v1"
	}
	if cfg.DefaultModel == "" {
		cfg.DefaultModel = "claude-3-5-haiku-20241022"
	}
	if cfg.Version == "" {
		cfg.Version = "2023-06-01"
	}

	// Anthropic memakai header "x-api-key" + "anthropic-version", bukan Bearer.
	client := httpclient.New(
		cfg.BaseURL,
		httpclient.WithAPIKeyHeader("x-api-key", cfg.APIKey),
		httpclient.WithHeader("anthropic-version", cfg.Version),
	)

	return &AnthropicProvider{
		client:       client,
		defaultModel: cfg.DefaultModel,
	}, nil
}

// Name memenuhi interface Provider.
func (p *AnthropicProvider) Name() string { return "anthropic" }

// --- Bentuk payload sesuai spesifikasi Messages API Anthropic ---

type anthropicRequest struct {
	Model       string             `json:"model"`
	System      string             `json:"system,omitempty"` // System prompt terpisah dari messages
	Messages    []anthropicMessage `json:"messages"`
	MaxTokens   int                `json:"max_tokens"` // WAJIB pada Anthropic
	Temperature float64            `json:"temperature,omitempty"`
}

type anthropicMessage struct {
	Role    string `json:"role"`    // hanya "user" | "assistant"
	Content string `json:"content"` // Anthropic menerima string langsung
}

type anthropicResponse struct {
	Model   string `json:"model"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Usage struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

// Chat memenuhi interface Provider: memanggil endpoint /messages.
func (p *AnthropicProvider) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	model := req.Model
	if model == "" {
		model = p.defaultModel
	}

	// Anthropic mewajibkan max_tokens; beri default wajar bila tidak diisi.
	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = 1024
	}

	// Pisahkan pesan "system" dari pesan percakapan, karena Anthropic
	// menaruh system prompt di field terpisah, bukan di array messages.
	var system string
	msgs := make([]anthropicMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		if m.Role == "system" {
			// Gabungkan bila ada lebih dari satu system message.
			if system != "" {
				system += "\n"
			}
			system += m.Content
			continue
		}
		msgs = append(msgs, anthropicMessage{Role: m.Role, Content: m.Content})
	}

	payload := anthropicRequest{
		Model:       model,
		System:      system,
		Messages:    msgs,
		MaxTokens:   maxTokens,
		Temperature: req.Temperature,
	}

	var out anthropicResponse
	if err := p.client.DoJSON(ctx, "POST", "/messages", payload, &out); err != nil {
		return nil, fmt.Errorf("anthropic chat gagal: %w", err)
	}

	if len(out.Content) == 0 {
		return nil, errors.New("anthropic tidak mengembalikan jawaban")
	}

	// Gabungkan seluruh blok teks pada response.
	var text string
	for _, c := range out.Content {
		if c.Type == "text" {
			text += c.Text
		}
	}

	return &ChatResponse{
		Content:      text,
		Model:        out.Model,
		InputTokens:  out.Usage.InputTokens,
		OutputTokens: out.Usage.OutputTokens,
	}, nil
}
