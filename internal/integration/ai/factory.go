package ai

import "fmt"

// FactoryConfig menampung seluruh opsi untuk membangun Provider via factory.
type FactoryConfig struct {
	Provider string // "openai" | "anthropic" (kosong = "openai")
	APIKey   string // API key eksternal
	BaseURL  string // Base URL (opsional)
	Model    string // Model default (opsional)
}

// NewProvider membuat Provider sesuai nilai cfg.Provider.
// Memudahkan penggantian vendor cukup lewat environment variable.
func NewProvider(cfg FactoryConfig) (Provider, error) {
	switch cfg.Provider {
	case "", "openai":
		return NewOpenAI(OpenAIConfig{
			APIKey:       cfg.APIKey,
			BaseURL:      cfg.BaseURL,
			DefaultModel: cfg.Model,
		})
	case "anthropic":
		return NewAnthropic(AnthropicConfig{
			APIKey:       cfg.APIKey,
			BaseURL:      cfg.BaseURL,
			DefaultModel: cfg.Model,
		})
	default:
		return nil, fmt.Errorf("AI provider tidak dikenal: %q (pilihan: openai, anthropic)", cfg.Provider)
	}
}
