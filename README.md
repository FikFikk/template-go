# template-go

Template starter project Go yang siap pakai. Tinggal clone, ganti nama module, isi `.env`, lalu jalankan. Sudah termasuk struktur folder idiomatic, graceful shutdown, structured logging, middleware autentikasi API key berotasi (30 menit), dev key statis, helper umum, dan health check.

## Fitur

- **Struktur idiomatic** mengikuti [Standard Go Project Layout](https://github.com/golang-standards/project-layout) (`cmd/`, `internal/`).
- **Health check** publik di `GET /health`.
- **API key wajib** (`X-Api-Key`) di setiap request terproteksi, berotasi otomatis tiap 30 menit (HMAC time-window, stateless).
- **Dev key statis** (`X-Api-Dev: ashari0716`) untuk mempermudah testing di environment non-production.
- **Structured logging** (JSON) via `log/slog` bawaan stdlib.
- **Graceful shutdown**, recovery dari panic, dan request logging.
- **Request ID** (`X-Request-Id`) per request untuk korelasi log, dan **CORS** middleware yang configurable via env.
- **Versioning** build-time (`/version`) via ldflags (versi, commit, build time).
- **Docker-ready**: multi-stage `Dockerfile` (image non-root minimal) + `docker-compose` berisi app + MySQL + PostgreSQL + MongoDB.
- **CI** (GitHub Actions) untuk build, vet, test (race), dan lint; plus `.golangci.yml` dan hot-reload `.air.toml`.
- **Helper** umum: UUID, random string, slugify, waktu WIB, coalesce.
- **Integrasi eksternal opsional** (aktif bila env-nya diisi):
  - **AI** (OpenAI & Anthropic) — `POST /api/v1/ai/ask`.
  - **Payment gateway** — `POST /api/v1/payment/charge`.
  - **API project lain** (service-to-service) via `internalapi`.
- **Database opsional** (MySQL/PostgreSQL via `database/sql`, dan MongoDB via driver resmi) dengan connection pooling, pola repository, dan health check terintegrasi.
- **Zero framework** — hanya stdlib `net/http` (router `ServeMux` Go 1.22+) + dependency kecil.

## Dokumentasi

- **[docs/API.md](docs/API.md)** — cara mengonsumsi API: health, ping, contoh request (curl/PowerShell/JS), dan cara klien produksi menghitung rotating key sendiri.
- **[docs/DEVELOPMENT.md](docs/DEVELOPMENT.md)** — panduan melanjutkan template: menambah endpoint/handler/middleware/config/helper/service baru beserta contohnya.
- **[docs/INTEGRATIONS.md](docs/INTEGRATIONS.md)** — integrasi service eksternal: memakai API key dari luar, contoh integrasi model AI, dan cara menambah integrasi baru.

## Struktur Folder

```
template-go/
├── cmd/
│   └── api/
│       └── main.go              # Entrypoint: load config, start server, graceful shutdown
├── internal/                     # Kode privat aplikasi (tidak bisa di-import project lain)
│   ├── apikey/
│   │   ├── apikey.go            # Manager API key berotasi (HMAC time-window)
│   │   └── apikey_test.go       # Unit test API key
│   ├── config/
│   │   └── config.go            # Load konfigurasi dari env / .env
│   ├── database/
│   │   └── database.go          # Koneksi DB SQL (MySQL/Postgres), pooling, health
│   ├── mongodb/
│   │   └── mongodb.go           # Koneksi MongoDB (driver v2), health (opsional)
│   ├── handler/
│   │   ├── health.go            # Handler health check (+ cek DB bila aktif)
│   │   ├── ping.go              # Contoh endpoint terproteksi
│   │   ├── ai.go                # Endpoint AI: POST /api/v1/ai/ask
│   │   ├── payment.go           # Endpoint payment: POST /api/v1/payment/charge
│   │   └── devkey.go            # Endpoint dev: lihat API key aktif
│   ├── helper/
│   │   └── helper.go            # Helper umum (UUID, random, slug, dll)
│   ├── integration/             # Integrasi service eksternal
│   │   ├── httpclient/
│   │   │   └── client.go        # Base HTTP client reusable
│   │   ├── ai/
│   │   │   ├── provider.go      # Interface Provider AI (bebas vendor)
│   │   │   ├── factory.go       # Pemilihan provider via AI_PROVIDER
│   │   │   ├── openai.go        # Implementasi OpenAI-compatible
│   │   │   └── anthropic.go     # Implementasi Anthropic/Claude
│   │   ├── payment/
│   │   │   └── payment.go       # Client payment gateway
│   │   └── internalapi/
│   │       └── internalapi.go   # Client API project lain (service-to-service)
│   ├── repository/
│   │   ├── user_repository.go   # Akses data SQL (pola repository)
│   │   └── article_repository.go # Akses data MongoDB (pola repository)
│   ├── middleware/
│   │   ├── apikey.go            # Middleware autentikasi API key
│   │   └── middleware.go        # Request ID, CORS, Logger, recover, chain
│   ├── response/
│   │   └── response.go          # Format response JSON standar
│   ├── service/
│   │   └── ai_service.go        # Business logic (membungkus provider AI)
│   ├── version/
│   │   └── version.go           # Info versi build (di-inject via ldflags)
│   └── router/
│       └── router.go            # Perakitan route + middleware
├── migrations/                   # Skema SQL contoh (dijalankan otomatis di compose)
│   ├── mysql/001_init.sql
│   └── postgres/001_init.sql
├── docs/
│   ├── API.md                    # Dokumentasi konsumsi API
│   ├── DEVELOPMENT.md            # Panduan menambah endpoint/fitur baru
│   └── INTEGRATIONS.md           # Panduan integrasi eksternal & AI
├── .github/workflows/ci.yml      # CI: build, vet, test (race), lint
├── .air.toml                     # Konfigurasi hot-reload (air)
├── .golangci.yml                 # Konfigurasi linter
├── .dockerignore
├── Dockerfile                    # Multi-stage build, image non-root minimal
├── docker-compose.yml            # App + MySQL + PostgreSQL + MongoDB
├── .env.example                  # Contoh konfigurasi
├── .gitignore
├── LICENSE                       # MIT
├── Makefile
├── go.mod
└── README.md
```

## Prasyarat

- **Go 1.22+** (router `ServeMux` dengan method pattern). Project ini dites pada Go 1.25.
  ```powershell
  go version
  ```

## Langkah Setup (Clone → Running → Health OK)

### 1. Clone & masuk folder

```powershell
git clone <url-repo-ini> nama-project-baru
cd nama-project-baru
```

### 2. Ganti nama module (opsional tapi disarankan)

Ganti `template-go` menjadi nama project kamu agar import path sesuai.

```powershell
# Ganti nama di go.mod dan seluruh import
go mod edit -module nama-project-baru
(Get-ChildItem -Recurse -Filter *.go) | ForEach-Object {
    (Get-Content $_.FullName) -replace 'template-go', 'nama-project-baru' | Set-Content $_.FullName
}
```

> Lewati langkah ini jika ingin tetap memakai nama `template-go`.

### 3. Siapkan environment

```powershell
Copy-Item .env.example .env
```

Lalu isi `API_KEY_SECRET` dengan string acak yang panjang. Generate cepat:

```powershell
# PowerShell
-join ((1..32) | ForEach-Object { '{0:x2}' -f (Get-Random -Max 256) })
```

Tempel hasilnya ke `API_KEY_SECRET` di file `.env`.

### 4. Install dependency

```powershell
go mod download
```

### 5. Jalankan server

```powershell
go run ./cmd/api
# atau: make run
```

Output yang diharapkan:

```json
{
  "time": "...",
  "level": "INFO",
  "msg": "server berjalan",
  "env": "development",
  "addr": ":8080"
}
```

### 6. Cek health (harus OK)

Buka terminal baru:

```powershell
Invoke-WebRequest -Uri "http://localhost:8080/health" -UseBasicParsing | Select-Object -ExpandProperty Content
```

Respons sukses:

```json
{
  "success": true,
  "message": "service sehat",
  "data": {
    "status": "ok",
    "uptime": "...",
    "go_version": "go1.25.3",
    "time": "..."
  }
}
```

Selesai. Server running dan health OK. 🎉

## Menjalankan dengan Docker (opsional)

Template sudah menyertakan `Dockerfile` (multi-stage, image non-root minimal) dan `docker-compose.yml` (app + MySQL + PostgreSQL + MongoDB).

```powershell
# Build image saja (versi di-inject via ldflags)
make docker-build

# Jalankan seluruh stack (app + database)
make docker-up        # atau: docker compose up -d

# Hentikan
make docker-down      # atau: docker compose down
```

> Database di compose bersifat opsional. Aktifkan koneksi dengan meng-uncomment env `DB_*`/`MONGO_*` pada service `app` di `docker-compose.yml`. Skema awal di `migrations/` otomatis dijalankan saat container database pertama kali dibuat.

## Hot-reload saat development

```powershell
make dev   # menjalankan air, auto-rebuild saat file .go berubah
```

> Butuh `air` terinstal: `go install github.com/air-verse/air@latest`.

## Cara Pakai API Key

Setiap request ke endpoint terproteksi (`/api/v1/*`) **wajib** menyertakan header API key.

### Mode Production — `X-Api-Key` (berotasi 30 menit)

Key dihitung dari `HMAC(API_KEY_SECRET, window_waktu)` dan berubah otomatis tiap 30 menit. Tidak ada state yang disimpan, jadi aman untuk multi-instance.

```powershell
Invoke-WebRequest -Uri "http://localhost:8080/api/v1/ping" -Headers @{ "X-Api-Key" = "<key-aktif>" } -UseBasicParsing
```

> Toleransi: key window sebelumnya tetap diterima selama 1 window agar request tidak gagal tepat saat pergantian key.

### Mode Development — `X-Api-Dev` (statis)

Hanya aktif bila `APP_ENV != production`. Praktis untuk testing tanpa perlu generate key.

```powershell
Invoke-WebRequest -Uri "http://localhost:8080/api/v1/ping" -Headers @{ "X-Api-Dev" = "ashari0716" } -UseBasicParsing
```

### Melihat API key aktif (dev only)

Endpoint `GET /dev/api-key` (hanya non-production) menampilkan key yang valid saat ini beserta waktu kedaluwarsa:

```powershell
Invoke-WebRequest -Uri "http://localhost:8080/dev/api-key" -Headers @{ "X-Api-Dev" = "ashari0716" } -UseBasicParsing | Select-Object -ExpandProperty Content
```

```json
{
  "success": true,
  "message": "API key window saat ini",
  "data": {
    "x_api_key": "e23e8d1b...186c6",
    "expires_at": "2026-05-31T07:30:00+07:00"
  }
}
```

> **Cara klien produksi mendapatkan key:** klien harus memiliki `API_KEY_SECRET` yang sama lalu menghitung HMAC time-window secara mandiri, ATAU disediakan endpoint terotentikasi lain (mis. setelah login) untuk menukar kredensial dengan API key aktif. Endpoint `/dev/api-key` sengaja dimatikan di production.

## Daftar Endpoint

| Method | Path             | Auth          | Deskripsi                                         |
| ------ | ---------------- | ------------- | ------------------------------------------------- |
| GET    | `/health`        | Publik        | Health check (termasuk status datastore aktif)    |
| GET    | `/version`       | Publik        | Info versi build (version, commit, build time)    |
| GET    | `/api/v1/ping`   | API key       | Contoh endpoint terproteksi                       |
| POST   | `/api/v1/ai/ask` | API key       | Tanya ke model AI (aktif bila `AI_API_KEY` diisi) |
| GET    | `/dev/api-key`   | API key (dev) | Lihat key aktif (non-prod only)                   |

## Konfigurasi (.env)

| Variabel               | Default       | Keterangan                                                          |
| ---------------------- | ------------- | ------------------------------------------------------------------- |
| `APP_NAME`             | `template-go` | Nama aplikasi                                                       |
| `APP_ENV`              | `development` | `development` \| `staging` \| `production`                          |
| `PORT`                 | `8080`        | Port HTTP server                                                    |
| `API_KEY_SECRET`       | _(wajib)_     | Secret untuk generate API key berotasi                              |
| `API_KEY_ROTATION`     | `30m`         | Interval rotasi. Format durasi Go (`30m`, `1h`) atau menit (`30`)   |
| `API_DEV_KEY`          | `ashari0716`  | Dev key statis (aktif bila `APP_ENV != production`)                 |
| `CORS_ALLOWED_ORIGINS` | _(kosong)_    | Origin diizinkan, dipisah koma. Kosong = CORS nonaktif, `*` = semua |

> **Pitfall:** server akan gagal start bila `API_KEY_SECRET` kosong. Ini disengaja agar tidak ada deploy dengan secret default yang mudah ditebak.

> Variabel integrasi opsional (`DB_*`, `MONGO_*`, `AI_*`, `PAYMENT_*`, `PARTNER_*`) lihat `.env.example`. Semua aman dibiarkan kosong — fitur terkait hanya aktif saat env-nya diisi.

## Perintah Pengembangan

```powershell
make run          # Jalankan server
make dev          # Hot-reload (air)
make build        # Compile ke bin/api (inject versi via ldflags)
make test         # Jalankan unit test
make cover        # Test + laporan coverage
make lint         # golangci-lint
make vet          # Analisis statis
make fmt          # Format kode
make tidy         # Rapikan go.mod
make docker-build # Build image Docker
make docker-up    # Jalankan stack via docker compose
make docker-down  # Hentikan stack
```

> Tanpa `make`: pakai perintah `go` langsung (`go run ./cmd/api`, `go test ./...`, dll).

## Menambah Endpoint Baru

1. Buat handler di `internal/handler/namamu.go`.
2. Daftarkan route di `internal/router/router.go`:
   - Publik: `mux.HandleFunc("GET /path", handler.NamaMu)`
   - Terproteksi: `mux.Handle("GET /api/v1/path", apiKeyMW(http.HandlerFunc(handler.NamaMu)))`
3. Pakai `response.Success` / `response.Error` agar format JSON konsisten.

## Catatan Produksi

- Set `APP_ENV=production` untuk menonaktifkan dev key & endpoint `/dev/api-key`.
- Gunakan `API_KEY_SECRET` yang kuat dan rahasia (mis. `openssl rand -hex 32`).
- Taruh di balik reverse proxy (Nginx/Caddy) untuk TLS.
- `make build` menghasilkan binary statis yang bisa langsung dijalankan tanpa Go runtime.
