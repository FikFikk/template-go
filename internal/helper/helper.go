package helper

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// NewUUID menghasilkan UUID v4 sebagai string.
func NewUUID() string {
	return uuid.NewString()
}

// RandomString menghasilkan string heksadesimal acak sepanjang n byte (2n karakter).
// Berguna untuk token, secret, atau ID sementara.
func RandomString(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Slugify mengubah teks menjadi slug URL-friendly (huruf kecil, tanda hubung).
func Slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	// Ganti semua karakter selain huruf/angka dengan tanda hubung.
	re := regexp.MustCompile(`[^a-z0-9]+`)
	s = re.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

// NowJakarta mengembalikan waktu sekarang dalam zona Asia/Jakarta (WIB).
// Fallback ke UTC bila data zona waktu tidak tersedia di sistem.
func NowJakarta() time.Time {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.Now().UTC()
	}
	return time.Now().In(loc)
}

// Coalesce mengembalikan nilai pertama yang tidak kosong dari daftar string.
func Coalesce(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
