package ai

import (
	"context"
	"errors"
	"fmt"

	"template-go/internal/integration/httpclient"
)

// OpenAIProvider adalah implementasi Provider untuk API
// OpenAI-compatible (OpenAI, Azure OpenAI, Groq, OpenRouter, dll).
type OpenAIProvider struct {
	client       *httpclient.Client // HTTP client dengan API key eksternal
	defaultModel string             // Model default bila request tidak menentukan
}

// OpenAIConfig menampung konfigurasi pembuatan provider.
type OpenAIConfig struct {
	APIKey       string // API key dari service eksternal (WAJIB)
	BaseURL      string // Base URL API, default "https://api.openai.com/v1"
	DefaultModel string // Model default, mis. "gpt-4o-mini"
}

// NewOpenAI membuat provider OpenAI-compatible.
func NewOpenAI(cfg OpenAIConfig) (*OpenAIProvider, error) {
	// API key eksternal wajib ada.
	if cfg.APIKey == "" {
		return nil, errors.New("API key AI provider wajib diisi")
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.openai.com/v1"
	}
	if cfg.DefaultModel == "" {
		cfg.DefaultModel = "gpt-4o-mini"
	}

	// Bangun HTTP client dengan Bearer token (API key eksternal).
	client := httpclient.New(
		cfg.BaseURL,
		httpclient.WithBearerToken(cfg.APIKey),
	)

	return &OpenAIProvider{
		client:       client,
		defaultModel: cfg.DefaultModel,
	}, nil
}

// Name memenuhi interface Provider.
func (p *OpenAIProvider) Name() string { return "openai" }

// --- Bentuk payload sesuai spesifikasi API OpenAI ---

type chatCompletionRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
}

type chatCompletionResponse struct {
	Model   string `json:"model"`
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
}

// Chat memenuhi interface Provider: memanggil endpoint /chat/completions.
func (p *OpenAIProvider) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	model := req.Model
	if model == "" {
		model = p.defaultModel
	}

	payload := chatCompletionRequest{
		Model:       model,
		Messages:    req.Messages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
	}

	var out chatCompletionResponse
	if err := p.client.DoJSON(ctx, "POST", "/chat/completions", payload, &out); err != nil {
		return nil, fmt.Errorf("openai chat gagal: %w", err)
	}

	if len(out.Choices) == 0 {
		return nil, errors.New("openai tidak mengembalikan jawaban")
	}

	return &ChatResponse{
		Content:      out.Choices[0].Message.Content,
		Model:        out.Model,
		InputTokens:  out.Usage.PromptTokens,
		OutputTokens: out.Usage.CompletionTokens,
	}, nil
}
