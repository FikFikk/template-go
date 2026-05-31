package apikey

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strconv"
	"time"
)

// Manager menghasilkan dan memvalidasi API key yang berotasi otomatis
// berdasarkan time-window. Key dihitung dari HMAC(secret, windowIndex)
// sehingga tidak perlu menyimpan state apa pun.
type Manager struct {
	secret   []byte        // Secret rahasia untuk HMAC
	rotation time.Duration // Lama satu window (mis. 30 menit)
}

// New membuat Manager baru. Jika rotation <= 0 dipakai default 30 menit.
func New(secret string, rotation time.Duration) *Manager {
	if rotation <= 0 {
		rotation = 30 * time.Minute
	}
	return &Manager{
		secret:   []byte(secret),
		rotation: rotation,
	}
}

// windowIndex menghitung indeks window waktu saat ini.
func (m *Manager) windowIndex(t time.Time) int64 {
	return t.Unix() / int64(m.rotation.Seconds())
}

// generate menghasilkan key untuk indeks window tertentu.
func (m *Manager) generate(window int64) string {
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(strconv.FormatInt(window, 10)))
	return hex.EncodeToString(mac.Sum(nil))
}

// Current mengembalikan API key yang valid untuk window saat ini.
func (m *Manager) Current() string {
	return m.generate(m.windowIndex(time.Now()))
}

// ExpiresAt mengembalikan waktu kapan key window saat ini kedaluwarsa.
func (m *Manager) ExpiresAt() time.Time {
	next := m.windowIndex(time.Now()) + 1
	return time.Unix(next*int64(m.rotation.Seconds()), 0)
}

// Validate memeriksa apakah key cocok dengan window saat ini ATAU window
// sebelumnya. Toleransi satu window mundur mencegah request gagal tepat
// saat pergantian key (clock skew / race di batas window).
func (m *Manager) Validate(key string) bool {
	now := m.windowIndex(time.Now())
	for _, w := range []int64{now, now - 1} {
		expected := m.generate(w)
		// Bandingkan dengan constant-time untuk mencegah timing attack.
		if subtle.ConstantTimeCompare([]byte(key), []byte(expected)) == 1 {
			return true
		}
	}
	return false
}
