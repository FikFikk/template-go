package ai

import "testing"

// TestNewProvider memastikan factory memilih implementasi yang benar
// berdasarkan nama provider.
func TestNewProvider(t *testing.T) {
	cases := []struct {
		name     string
		provider string
		wantName string
		wantErr  bool
	}{
		{"default kosong jadi openai", "", "openai", false},
		{"openai eksplisit", "openai", "openai", false},
		{"anthropic", "anthropic", "anthropic", false},
		{"tidak dikenal", "gemini", "", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, err := NewProvider(FactoryConfig{
				Provider: tc.provider,
				APIKey:   "dummy-key",
			})
			if tc.wantErr {
				if err == nil {
					t.Fatal("seharusnya error")
				}
				return
			}
			if err != nil {
				t.Fatalf("error tak terduga: %v", err)
			}
			if p.Name() != tc.wantName {
				t.Errorf("Name() = %q, ingin %q", p.Name(), tc.wantName)
			}
		})
	}
}
