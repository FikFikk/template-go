# Panduan Pengembangan

Cara melanjutkan template ini: menambah endpoint baru, handler, middleware, config, helper, sampai test. Ikuti pola yang sudah ada agar konsisten.

- [Alur Sebuah Request](#alur-sebuah-request)
- [Di Mana Menaruh Kode?](#di-mana-menaruh-kode)
- [Menambah Endpoint Baru](#menambah-endpoint-baru)
  - [1. Endpoint publik sederhana](#1-endpoint-publik-sederhana)
  - [2. Endpoint terproteksi (butuh API key)](#2-endpoint-terproteksi-butuh-api-key)
  - [3. Endpoint dengan request body (POST)](#3-endpoint-dengan-request-body-post)
- [Menambah Konfigurasi Baru](#menambah-konfigurasi-baru)
- [Menambah Helper Baru](#menambah-helper-baru)
- [Menambah Middleware Baru](#menambah-middleware-baru)
- [Menambah Layer Service / Business Logic](#menambah-layer-service--business-logic)
- [Menulis Test](#menulis-test)
- [Konvensi & Checklist](#konvensi--checklist)

---

## Alur Sebuah Request

```mermaid
flowchart LR
    A[Client] --> B[Recover MW]
    B --> C[Logger MW]
    C --> D{Router\nServeMux}
    D -->|publik| E[Handler]
    D -->|terproteksi| F[APIKey MW] --> E
    E --> G[response.JSON]
    G --> A
```

Urutan: **Recover** (terluar, tangkap panic) → **Logger** (catat request) → **Router** (cocokkan path) → **APIKey** (hanya route terproteksi) → **Handler** (logika) → **response** (tulis JSON).

---

## Di Mana Menaruh Kode?

| Kebutuhan                         | Lokasi                          |
| --------------------------------- | ------------------------------- |
| Endpoint/logika HTTP baru         | `internal/handler/`             |
| Pendaftaran route                 | `internal/router/router.go`     |
| Middleware baru                   | `internal/middleware/`          |
| Variabel konfigurasi/env baru     | `internal/config/config.go`     |
| Fungsi util yang dipakai berulang | `internal/helper/helper.go`     |
| Format/helper response            | `internal/response/response.go` |
| Business logic / akses data       | `internal/service/` (buat baru) |
| Entrypoint & wiring               | `cmd/api/main.go`               |

> Semua di bawah `internal/` bersifat privat — tidak bisa di-import project lain. Itu disengaja untuk kode aplikasi.

---

## Menambah Endpoint Baru

### 1. Endpoint publik sederhana

Misal mau menambah `GET /version`.

**Langkah A — buat handler** di `internal/handler/version.go`:

```go
package handler

import (
	"net/http"

	"template-go/internal/response"
)

// Version mengembalikan versi aplikasi. Endpoint publik tanpa API key.
func Version(w http.ResponseWriter, r *http.Request) {
	response.Success(w, "versi aplikasi", map[string]any{
		"version": "1.0.0",
	})
}
```

**Langkah B — daftarkan route** di `internal/router/router.go`, pada bagian route publik:

```go
// --- Route publik (tanpa API key) ---
mux.HandleFunc("GET /health", handler.Health)
mux.HandleFunc("GET /version", handler.Version) // <-- tambahkan
```

Selesai. Test:

```powershell
Invoke-WebRequest -Uri "http://localhost:8080/version" -UseBasicParsing | Select-Object -ExpandProperty Content
```

---

### 2. Endpoint terproteksi (butuh API key)

Misal `GET /api/v1/profile`.

**Langkah A — handler** di `internal/handler/profile.go`:

```go
package handler

import (
	"net/http"

	"template-go/internal/response"
)

// Profile contoh endpoint terproteksi.
func Profile(w http.ResponseWriter, r *http.Request) {
	response.Success(w, "data profil", map[string]any{
		"name": "Fikri",
		"role": "developer",
	})
}
```

**Langkah B — daftarkan dengan middleware** `apiKeyMW` di `router.go`:

```go
// --- Route terproteksi (wajib API key) ---
mux.Handle("GET /api/v1/ping", apiKeyMW(http.HandlerFunc(handler.Ping)))
mux.Handle("GET /api/v1/profile", apiKeyMW(http.HandlerFunc(handler.Profile))) // <-- tambahkan
```

> Bedanya dengan publik: pakai `mux.Handle(...)` dan bungkus handler dengan `apiKeyMW(...)`.

---

### 3. Endpoint dengan request body (POST)

Misal `POST /api/v1/users` yang menerima JSON.

**Handler** di `internal/handler/users.go`:

```go
package handler

import (
	"encoding/json"
	"net/http"

	"template-go/internal/response"
)

// createUserRequest adalah bentuk body yang diharapkan.
type createUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// CreateUser membuat user baru dari JSON body.
func CreateUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest

	// Decode body; tolak bila JSON tidak valid.
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "body JSON tidak valid")
		return
	}

	// Validasi sederhana.
	if req.Name == "" || req.Email == "" {
		response.Error(w, http.StatusBadRequest, "name dan email wajib diisi")
		return
	}

	// TODO: panggil service untuk simpan ke DB di sini.

	response.JSON(w, http.StatusCreated, response.Envelope{
		Success: true,
		Message: "user berhasil dibuat",
		Data:    req,
	})
}
```

**Daftarkan** di `router.go`:

```go
mux.Handle("POST /api/v1/users", apiKeyMW(http.HandlerFunc(handler.CreateUser)))
```

Test:

```powershell
Invoke-WebRequest -Uri "http://localhost:8080/api/v1/users" -Method POST `
  -Headers @{ "X-Api-Dev" = "ashari0716"; "Content-Type" = "application/json" } `
  -Body '{"name":"Fikri","email":"fikri@mail.com"}' -UseBasicParsing |
  Select-Object -ExpandProperty Content
```

---

## Menambah Konfigurasi Baru

Misal butuh `DATABASE_URL`.

**Langkah A** — tambahkan field di struct `Config` (`internal/config/config.go`):

```go
type Config struct {
	// ...existing fields...
	DatabaseURL string // URL koneksi database
}
```

**Langkah B** — baca di fungsi `Load()`:

```go
cfg := &Config{
	// ...existing...
	DatabaseURL: getEnv("DATABASE_URL", ""),
}
```

**Langkah C** — dokumentasikan di `.env.example`:

```env
DATABASE_URL=postgres://user:pass@localhost:5432/dbname
```

> Bila variabel **wajib**, tambahkan validasi di `Load()` seperti pola `API_KEY_SECRET` (return error bila kosong).

---

## Menambah Helper Baru

Tambahkan fungsi ke `internal/helper/helper.go`. Helper harus murni (stateless) dan reusable. Contoh:

```go
// IsValidEmail mengecek format email sederhana.
func IsValidEmail(s string) bool {
	re := regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	return re.MatchString(s)
}
```

Pakai di mana saja: `helper.IsValidEmail(req.Email)`.

---

## Menambah Middleware Baru

Middleware bertipe `func(http.Handler) http.Handler`. Contoh middleware CORS sederhana di `internal/middleware/cors.go`:

```go
package middleware

import "net/http"

// CORS menambahkan header CORS dasar ke setiap response.
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "X-Api-Key, X-Api-Dev, Content-Type")

		// Tangani preflight request.
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
```

**Pasang secara global** di `router.go` lewat `Chain`:

```go
return middleware.Chain(mux,
	middleware.Recover(logger),
	middleware.Logger(logger),
	middleware.CORS, // <-- tambahkan
)
```

> Urutan penting: middleware paling atas di `Chain` adalah yang terluar (dieksekusi pertama).

---

## Menambah Layer Service / Business Logic

Untuk logika yang lebih kompleks (akses DB, integrasi eksternal), pisahkan dari handler agar mudah ditest. Buat folder baru `internal/service/`.

Contoh `internal/service/user.go`:

```go
package service

import "errors"

// User merepresentasikan entitas user.
type User struct {
	ID    string
	Name  string
	Email string
}

// UserService menampung logika terkait user.
type UserService struct {
	// di sini biasanya ada dependency seperti *sql.DB atau repository
}

// NewUserService membuat instance UserService.
func NewUserService() *UserService {
	return &UserService{}
}

// Create memvalidasi dan menyimpan user baru.
func (s *UserService) Create(name, email string) (*User, error) {
	if name == "" || email == "" {
		return nil, errors.New("name dan email wajib diisi")
	}
	// TODO: simpan ke database
	return &User{ID: "generated-id", Name: name, Email: email}, nil
}
```

Handler memanggil service, bukan menulis logika langsung. Pola ini disebut **separation of concerns**: handler urus HTTP, service urus bisnis.

> Untuk wiring, buat service di `main.go` lalu suntikkan ke handler/router (dependency injection manual).

---

## Menulis Test

Letakkan test di package yang sama dengan akhiran `_test.go`. Contoh test handler memakai `httptest`:

```go
package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	Health(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, ingin %d", rec.Code, http.StatusOK)
	}
}
```

Jalankan:

```powershell
go test ./...          # semua
go test ./internal/... -v
```

---

## Konvensi & Checklist

**Konvensi:**

- Nama file handler = nama fitur (`users.go`, `profile.go`).
- Satu handler = satu tanggung jawab.
- Selalu balas via `response.Success` / `response.Error` agar format JSON konsisten.
- Komentar kode dalam Bahasa Indonesia.
- Endpoint terproteksi selalu di bawah prefix `/api/v1/`.
- Versi API lewat path (`/api/v1`, `/api/v2`) bila ada breaking change.

**Checklist menambah endpoint:**

- [ ] Buat handler di `internal/handler/`.
- [ ] Daftarkan route di `internal/router/router.go` (publik atau dibungkus `apiKeyMW`).
- [ ] Pakai `response.*` untuk output.
- [ ] Tambah validasi input bila ada body/query.
- [ ] Tulis test bila ada logika.
- [ ] `go build ./... && go test ./...` hijau.
- [ ] Update `docs/API.md` dengan endpoint baru.
