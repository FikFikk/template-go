package apikey

import (
	"testing"
	"time"
)

// TestValidateCurrentKey memastikan key window saat ini dianggap valid.
func TestValidateCurrentKey(t *testing.T) {
	m := New("secret-test", 30*time.Minute)
	key := m.Current()

	if !m.Validate(key) {
		t.Fatalf("key window saat ini seharusnya valid")
	}
}

// TestValidateInvalidKey memastikan key sembarang ditolak.
func TestValidateInvalidKey(t *testing.T) {
	m := New("secret-test", 30*time.Minute)

	if m.Validate("key-palsu") {
		t.Fatalf("key palsu seharusnya ditolak")
	}
}

// TestKeyRotation memastikan key berubah saat pindah window.
func TestKeyRotation(t *testing.T) {
	m := New("secret-test", 30*time.Minute)

	w0 := m.generate(100)
	w1 := m.generate(101)

	if w0 == w1 {
		t.Fatalf("key antar window berbeda seharusnya tidak sama")
	}
}
