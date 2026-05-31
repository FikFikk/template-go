// Package version menyimpan informasi versi build. Nilai-nilai ini
// di-inject saat kompilasi via ldflags, mis:
//
//	go build -ldflags "-X template-go/internal/version.Version=1.0.0 \
//	  -X template-go/internal/version.Commit=$(git rev-parse --short HEAD) \
//	  -X template-go/internal/version.BuildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
//
// Lihat Makefile target `build` untuk contoh lengkap.
package version

// Variabel di-set saat build via -ldflags. Default "dev" untuk run lokal.
var (
	Version   = "dev"     // Versi rilis (mis. tag git)
	Commit    = "none"    // Commit hash pendek
	BuildTime = "unknown" // Waktu build (UTC)
)

// Info merangkum informasi versi untuk ditampilkan via endpoint /version.
type Info struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildTime string `json:"build_time"`
}

// Get mengembalikan snapshot informasi versi saat ini.
func Get() Info {
	return Info{
		Version:   Version,
		Commit:    Commit,
		BuildTime: BuildTime,
	}
}
