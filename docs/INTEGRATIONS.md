# Integrasi Service Eksternal

Panduan memanggil service/API pihak ketiga dari aplikasi ini — termasuk cara memakai **API key dari luar** dan contoh nyata **integrasi ke model AI**. Strukturnya dirancang agar mudah menambah integrasi baru (payment gateway, email, storage, LLM lain) tanpa mengubah handler.

- [Filosofi Struktur](#filosofi-struktur)
- [Layout Folder](#layout-folder)
- [Base HTTP Client](#base-http-client)
- [Cara Memakai API Key dari Luar](#cara-memakai-api-key-dari-luar)
- [Contoh: Integrasi Model AI](#contoh-integrasi-model-ai)
- [Mencoba Endpoint AI](#mencoba-endpoint-ai)
- [Koneksi Database (SQL)](#koneksi-database-sql)
- [Koneksi MongoDB](#koneksi-mongodb)
- [Integrasi Payment Gateway](#integrasi-payment-gateway)
- [Integrasi API Project Lain (Service-to-Service)](#integrasi-api-project-lain-service-to-service)
- [Menambah Integrasi Baru (Template)](#menambah-integrasi-baru-template)
- [Mengganti Provider AI](#mengganti-provider-ai)

---

## Filosofi Struktur

Setiap integrasi eksternal dipisah dalam package sendiri di bawah `internal/integration/`. Tiga prinsip:

1. **Base client reusable** — semua HTTP call lewat `httpclient` (timeout, header, JSON, error konsisten).
2. **Interface dulu, implementasi belakangan** — definisikan kontrak (mis. `ai.Provider`), lalu buat implementasi per vendor. Mengganti vendor tidak menyentuh kode pemanggil.
3. **Dependency injection** — provider dibuat di `main.go`, disuntikkan ke service, lalu ke handler. Tidak ada global state, mudah ditest.

```mermaid
flowchart TD
    A[main.go<br/>baca API key dari config] --> B[Provider<br/>internal/integration/ai]
    B --> C[Service<br/>internal/service]
    C --> D[Handler<br/>internal/handler]
    D --> E[Router]
    B -.pakai.-> F[httpclient<br/>base HTTP client]
    F -->|API key eksternal| G[(Service Eksternal<br/>mis. OpenAI)]
```

---

## Layout Folder

```
internal/
├── database/
│   └── database.go              # Koneksi DB SQL (MySQL/Postgres), pooling, health
├── mongodb/
│   └── mongodb.go               # Koneksi MongoDB (driver v2), health (opsional)
├── repository/
│   ├── user_repository.go       # Akses data SQL (pola repository)
│   └── article_repository.go    # Akses data MongoDB (pola repository)
├── integration/                  # Semua integrasi eksternal di sini
│   ├── httpclient/
│   │   └── client.go            # Base HTTP client reusable (timeout, auth, JSON)
│   ├── ai/
│   │   ├── provider.go          # Interface Provider + tipe Message/ChatRequest
│   │   ├── factory.go           # Pemilihan provider via AI_PROVIDER
│   │   ├── openai.go            # Implementasi OpenAI-compatible (pakai API key luar)
│   │   └── anthropic.go         # Implementasi Anthropic/Claude (pakai API key luar)
│   ├── payment/
│   │   └── payment.go           # Client payment gateway (Bearer key dari luar)
│   └── internalapi/
│       └── internalapi.go       # Client ke API project lain (service-to-service)
├── service/
│   └── ai_service.go            # Business logic yang membungkus provider AI
└── handler/
    ├── ai.go                    # Endpoint HTTP POST /api/v1/ai/ask
    └── payment.go               # Endpoint HTTP POST /api/v1/payment/charge
```

---

## Base HTTP Client

`internal/integration/httpclient/client.go` adalah fondasi semua integrasi. Dibuat dengan **functional options** agar fleksibel:

```go
// Client dengan Bearer token (API key eksternal)
client := httpclient.New(
    "https://api.openai.com/v1",
    httpclient.WithBearerToken("sk-xxx"),
    httpclient.WithTimeout(30*time.Second),
)

// Atau API key di header custom
client := httpclient.New(
    "https://api.layanan.com",
    httpclient.WithAPIKeyHeader("X-Api-Key", "key-dari-luar"),
)

// Kirim request JSON & decode response
var out SomeResponse
err := client.DoJSON(ctx, "POST", "/endpoint", requestBody, &out)
```

Opsi autentikasi yang tersedia:

| Opsi                            | Header yang dihasilkan          | Untuk service yang...           |
| ------------------------------- | ------------------------------- | ------------------------------- |
| `WithBearerToken(token)`        | `Authorization: Bearer <token>` | pakai OAuth/Bearer (OpenAI dll) |
| `WithAPIKeyHeader(header, key)` | `<header>: <key>`               | pakai header API key custom     |
| `WithHeader(key, value)`        | header bebas                    | kebutuhan khusus                |

Response non-2xx otomatis jadi `*httpclient.APIError` yang memuat status code + body untuk debugging.

---

## Cara Memakai API Key dari Luar

API key milik service pihak ketiga **tidak boleh di-hardcode**. Alurnya:

1. **Simpan di `.env`** (jangan commit):
   ```env
   AI_API_KEY=sk-proj-xxxxxxxxxxxx
   ```
2. **Baca lewat config** (`internal/config/config.go`):
   ```go
   AIAPIKey: getEnv("AI_API_KEY", ""),
   ```
3. **Suntikkan ke client** saat membuat provider (`main.go`):
   ```go
   provider, _ := ai.NewOpenAI(ai.OpenAIConfig{ APIKey: cfg.AIAPIKey })
   ```

Dengan begitu key hanya hidup di environment, bukan di source code.

> **Pitfall:** jangan log nilai API key. Saat butuh logging, cukup catat nama provider atau 4 karakter terakhir.

---

## Contoh: Integrasi Model AI

Integrasi AI memakai pola interface agar bebas vendor.

### 1. Interface (`internal/integration/ai/provider.go`)

```go
type Provider interface {
    Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error)
    Name() string
}
```

### 2. Implementasi OpenAI-compatible (`internal/integration/ai/openai.go`)

Bekerja untuk OpenAI, Azure OpenAI, Groq, OpenRouter, dan API apa pun yang kompatibel dengan format `/chat/completions`. Cukup ganti `BaseURL`.

```go
provider, err := ai.NewOpenAI(ai.OpenAIConfig{
    APIKey:       cfg.AIAPIKey,   // API key dari luar
    BaseURL:      cfg.AIBaseURL,  // kosong = https://api.openai.com/v1
    DefaultModel: cfg.AIModel,    // kosong = gpt-4o-mini
})
```

### 3. Service (`internal/service/ai_service.go`)

Membungkus provider dengan logika aplikasi (mis. menambah system prompt):

```go
svc := service.NewAIService(provider)
answer, err := svc.Ask(ctx, "Apa itu Go?")
```

### 4. Handler & Route

Endpoint `POST /api/v1/ai/ask` didaftarkan otomatis **hanya bila `AI_API_KEY` diisi** (lihat `router.go` & `main.go`). Bila kosong, integrasi AI mati tanpa error — aman untuk template.

---

## Mencoba Endpoint AI

Isi `AI_API_KEY` di `.env` lalu restart server.

**curl**

```bash
curl http://localhost:8080/api/v1/ai/ask \
  -H "X-Api-Dev: ashari0716" \
  -H "Content-Type: application/json" \
  -d '{"question":"Jelaskan apa itu goroutine secara singkat"}'
```

**PowerShell**

```powershell
Invoke-WebRequest -Uri "http://localhost:8080/api/v1/ai/ask" -Method POST `
  -Headers @{ "X-Api-Dev" = "ashari0716"; "Content-Type" = "application/json" } `
  -Body '{"question":"Jelaskan apa itu goroutine secara singkat"}' -UseBasicParsing |
  Select-Object -ExpandProperty Content
```

**Response 200**

```json
{
  "success": true,
  "message": "jawaban AI",
  "data": {
    "question": "Jelaskan apa itu goroutine secara singkat",
    "answer": "Goroutine adalah ..."
  }
}
```

**Response 502** (bila API key luar salah / service down)

```json
{ "success": false, "error": "gagal memproses ke AI: openai chat gagal: ..." }
```

---

## Koneksi Database (SQL)

Template ini mendukung **MySQL** dan **PostgreSQL** lewat `database/sql` standar, lengkap dengan connection pooling dan health check. Database bersifat **opsional** — hanya aktif bila `DB_DRIVER` & `DB_DSN` diisi, jadi template tetap jalan tanpa database.

### 1. Konfigurasi (`.env`)

Format DSN MySQL: `user:pass@tcp(HOST:PORT)/dbname?param=value`

```env
DB_DRIVER=mysql
# Lokal (Laragon, root tanpa password):
DB_DSN=root:@tcp(127.0.0.1:3306)/template_go?parseTime=true
# Lokal (root + password):
# DB_DSN=root:secret@tcp(127.0.0.1:3306)/template_go?parseTime=true
# IP public / remote server (TLS):
# DB_DSN=appuser:passw0rd@tcp(203.0.113.10:3306)/template_go?parseTime=true&tls=true
```

Format DSN PostgreSQL (URL): `postgres://user:pass@HOST:PORT/dbname?sslmode=MODE`

```env
DB_DRIVER=postgres
# Lokal:
DB_DSN=postgres://postgres:secret@127.0.0.1:5432/template_go?sslmode=disable
# IP public / remote (wajib SSL):
# DB_DSN=postgres://appuser:passw0rd@203.0.113.10:5432/template_go?sslmode=require
```

> **Pitfall MySQL:** wajib tambahkan `?parseTime=true` agar kolom `DATETIME`/`TIMESTAMP` ter-scan ke `time.Time`. Tanpa ini, scan ke `time.Time` akan error.
>
> **Pitfall koneksi publik:** untuk DB yang diakses lewat IP public, **jangan** pakai `sslmode=disable` (Postgres) atau koneksi tanpa `tls` (MySQL) — kredensial bisa tersadap. Pakai `sslmode=require`/`verify-full` atau `&tls=true`, dan batasi akses lewat firewall/security group ke IP aplikasi saja.

### 2. Koneksi (`internal/database/database.go`)

`database.New` membuka koneksi, mengatur pool, lalu memverifikasi dengan `Ping`:

```go
db, err := database.New(ctx, database.Config{
    Driver: cfg.DBDriver,
    DSN:    cfg.DBDSN,
})
// pooling default: MaxOpenConns=25, MaxIdleConns=5, ConnMaxLifetime=5m
```

Driver dipetakan otomatis: `postgres`/`postgresql` → driver `pgx`. MySQL pakai `go-sql-driver/mysql`.

### 3. Pola Repository (`internal/repository/user_repository.go`)

Akses data dipisah dari handler memakai **pola repository**. Selalu pakai query berparameter untuk mencegah SQL injection:

```go
repo := repository.NewUserRepository(db)
user, err := repo.FindByID(ctx, 1)   // (nil, nil) bila tidak ada
id, err := repo.Create(ctx, "Budi", "budi@mail.com")
```

> **Pitfall placeholder:** MySQL pakai `?`, PostgreSQL pakai `$1, $2`. Repository contoh memakai `?` (MySQL). Bila pindah ke Postgres, sesuaikan placeholder di query.

### 4. Health Check

Bila DB dikonfigurasi, endpoint `GET /health` otomatis ikut memeriksa koneksi DB dan mengembalikan `503` + `"status":"degraded"` bila DB tidak sehat:

```json
{
  "success": true,
  "message": "service sehat",
  "data": { "status": "ok", "database": "ok" }
}
```

---

## Koneksi MongoDB

MongoDB **tidak** memakai layer `database/sql` di atas — ia bukan SQL, jadi punya package sendiri di `internal/mongodb/` dengan driver resmi `go.mongodb.org/mongo-driver/v2`. Tetap **opsional**: hanya aktif bila `MONGO_URI` diisi.

> **Kenapa terpisah?** Driver SQL (`database/sql`) berbasis query + baris/kolom. MongoDB berbasis dokumen BSON dengan API `Collection.FindOne/InsertOne`. Memaksakan keduanya ke satu abstraksi justru bikin bocor. Karena itu dipisah: `database.go` untuk SQL, `mongodb.go` untuk Mongo.

### 1. Konfigurasi (`.env`)

```env
# Lokal single node:
MONGO_URI=mongodb://127.0.0.1:27017
# Lokal + auth:
# MONGO_URI=mongodb://root:secret@127.0.0.1:27017/?authSource=admin
# IP public / remote (TLS):
# MONGO_URI=mongodb://appuser:passw0rd@203.0.113.10:27017/?authSource=admin&tls=true
# Atlas / replica set (SRV):
# MONGO_URI=mongodb+srv://user:pass@cluster0.xxxxx.mongodb.net/?retryWrites=true&w=majority
MONGO_DATABASE=template_go
```

### 2. Koneksi (`internal/mongodb/mongodb.go`)

```go
mongoDB, err := mongodb.New(ctx, mongodb.Config{
    URI:      cfg.MongoURI,
    Database: cfg.MongoDatabase,
})
coll := mongoDB.Collection("articles") // handle koleksi
```

> **Pitfall driver v2:** mulai v2, `mongo.Connect()` **tidak lagi menerima `context`**, dan `primitive.ObjectID` pindah jadi `bson.ObjectID` (import `go.mongodb.org/mongo-driver/v2/bson`). Driver v1 sudah deprecated — jangan dipakai untuk project baru.

### 3. Pola Repository (`internal/repository/article_repository.go`)

```go
repo := repository.NewArticleRepository(mongoDB)
id, err := repo.Create(ctx, "Judul", "Isi artikel")  // kembalikan ObjectID hex
art, err := repo.FindByID(ctx, id)                    // (nil, nil) bila 404
```

> **Pitfall ObjectID:** `_id` MongoDB bertipe `ObjectID`, bukan string. Konversi dari/ke hex pakai `bson.ObjectIDFromHex(id)` dan `oid.Hex()`. Format hex yang salah harus ditangani sebagai error input (bukan 500).

### 4. Health Check

Sama seperti SQL — bila `MONGO_URI` diisi, `/health` ikut menampilkan `"mongodb":"ok"`. Bila beberapa datastore aktif sekaligus, semua diperiksa:

```json
{
  "success": true,
  "message": "service sehat",
  "data": { "status": "ok", "database": "ok", "mongodb": "ok" }
}
```

Bila salah satu datastore tidak sehat, `status` jadi `"degraded"` dan HTTP `503`.

### Menambah datastore lain (Redis, dll)

Pola yang sama berlaku untuk datastore apa pun:

1. Buat package sendiri (mis. `internal/redis/`) dengan fungsi `New(...)`, `Close(...)`, dan `Health(ctx) error`.
2. Di `main.go`, buka koneksi **hanya bila** env-nya diisi (guard `if cfg.RedisURL != ""`).
3. Daftarkan ke `healthCheckers["redis"] = client` agar ikut health check.
4. Tutup di `defer` saat shutdown.

Selama mengikuti guard `if env != ""`, datastore yang tidak dikonfigurasi **tidak akan membuka koneksi dan tidak menyebabkan error** — template tetap jalan apa adanya.

---

## Integrasi Payment Gateway

Contoh memanggil payment gateway eksternal (pola Midtrans/Xendit) memakai server key sebagai Bearer token. Endpoint `POST /api/v1/payment/charge` aktif **hanya bila `PAYMENT_API_KEY` diisi**.

### Konfigurasi

```env
PAYMENT_API_KEY=sk_test_xxxxxxxx
PAYMENT_BASE_URL=https://api.gateway.com/v1
```

### Pemakaian

```go
client, _ := payment.New(payment.Config{
    APIKey:  cfg.PaymentAPIKey,
    BaseURL: cfg.PaymentBaseURL,
})
res, err := client.CreateCharge(ctx, payment.ChargeRequest{
    OrderID: "ORD-1",
    Amount:  50000,        // currency default "IDR"
})
// res.PaymentURL → redirect user untuk bayar
```

### Mencoba Endpoint

```bash
curl http://localhost:8080/api/v1/payment/charge \
  -H "X-Api-Dev: ashari0716" \
  -H "Content-Type: application/json" \
  -d '{"order_id":"ORD-1","amount":50000}'
```

> **Pitfall:** jangan pernah memproses pembayaran berdasarkan response sinkron saja. Untuk produksi, verifikasi status final lewat **webhook** dari gateway dan validasi signature-nya.

---

## Integrasi API Project Lain (Service-to-Service)

Contoh memanggil API milik project lain dalam ekosistem yang sama. Memakai header `X-Api-Key` — konsisten dengan skema autentikasi service ini sendiri.

### Konfigurasi

```env
PARTNER_API_KEY=key-antar-service
PARTNER_BASE_URL=https://service-lain.internal/v1
```

### Pemakaian

```go
client, _ := internalapi.New(internalapi.Config{
    APIKey:  cfg.PartnerAPIKey,
    BaseURL: cfg.PartnerBaseURL,
})
product, err := client.GetProduct(ctx, "42")  // (nil, nil) bila 404
```

`GetProduct` memperlakukan `404` sebagai "data tidak ada" (`nil, nil`), bukan error fatal — pola yang berguna saat memanggil service lain. Status error lain tetap dikembalikan sebagai error.

> **Pitfall:** komunikasi antar-service idealnya lewat jaringan internal/private. Bila lewat publik, pastikan TLS dan rotasi API key berkala. Selalu set timeout (sudah default 30s di `httpclient`) agar tidak menggantung saat service partner lambat.

---

## Menambah Integrasi Baru (Template)

Misal integrasi ke layanan kurir yang pakai header `X-Api-Key`. Buat `internal/integration/shipping/shipping.go`:

```go
package shipping

import (
	"context"

	"template-go/internal/integration/httpclient"
)

// Client membungkus pemanggilan API kurir.
type Client struct {
	http *httpclient.Client
}

// New membuat client dengan API key dari luar.
func New(apiKey string) *Client {
	return &Client{
		http: httpclient.New(
			"https://api.kurir.com/v1",
			httpclient.WithAPIKeyHeader("X-Api-Key", apiKey),
		),
	}
}

// rateResponse adalah bentuk response dari API kurir.
type rateResponse struct {
	Cost int `json:"cost"`
}

// CheckRate mengecek ongkir ke kota tujuan.
func (c *Client) CheckRate(ctx context.Context, destination string) (int, error) {
	var out rateResponse
	err := c.http.DoJSON(ctx, "POST", "/rates", map[string]string{
		"destination": destination,
	}, &out)
	if err != nil {
		return 0, err
	}
	return out.Cost, nil
}
```

Lalu: tambah `SHIPPING_API_KEY` di config → buat client di `main.go` → suntik ke service/handler → daftarkan route. Pola sama persis dengan AI.

**Checklist integrasi baru:**

- [ ] Buat package di `internal/integration/<nama>/`.
- [ ] Pakai `httpclient` sebagai base (jangan bikin `http.Client` sendiri).
- [ ] API key dibaca dari config (`.env`), bukan hardcode.
- [ ] Bila ada beberapa vendor, definisikan interface dulu.
- [ ] Bungkus dengan service bila ada business logic.
- [ ] Suntik via dependency injection di `main.go`.
- [ ] Dokumentasikan endpoint baru di `docs/API.md`.

---

## Memilih & Mengganti Provider AI

Template ini sudah menyertakan **dua provider fungsional**: OpenAI dan Anthropic. Pemilihan dilakukan lewat env `AI_PROVIDER` tanpa mengubah kode.

```env
AI_PROVIDER=openai      # atau: anthropic
AI_API_KEY=...          # key sesuai provider yang dipilih
AI_BASE_URL=            # kosongkan untuk pakai default per provider
AI_MODEL=               # kosongkan untuk pakai default per provider
```

Default model per provider:

| Provider    | Auth header                       | Endpoint            | Default model               |
| ----------- | --------------------------------- | ------------------- | --------------------------- |
| `openai`    | `Authorization: Bearer <key>`     | `/chat/completions` | `gpt-4o-mini`               |
| `anthropic` | `x-api-key` + `anthropic-version` | `/messages`         | `claude-3-5-haiku-20241022` |

### Factory: satu pintu pembuatan provider

`internal/integration/ai/factory.go` memetakan `AI_PROVIDER` ke implementasi yang tepat:

```go
provider, err := ai.NewProvider(ai.FactoryConfig{
    Provider: cfg.AIProvider, // "openai" | "anthropic"
    APIKey:   cfg.AIAPIKey,
    BaseURL:  cfg.AIBaseURL,
    Model:    cfg.AIModel,
})
```

`main.go` cukup memanggil factory ini. Service & handler **tidak menyentuh** detail vendor sama sekali — itulah keuntungan abstraksi interface `ai.Provider`.

### Catatan implementasi Anthropic

`internal/integration/ai/anthropic.go` menangani perbedaan Messages API:

- **System prompt dipisah** dari array `messages` ke field `system` (provider otomatis memisahkan pesan ber-role `system`).
- **`max_tokens` wajib** — diberi default `1024` bila request tidak menentukan.
- **Response berupa array `content`** — seluruh blok bertipe `text` digabung jadi satu jawaban.

### Menambah provider ketiga

Untuk menambah vendor lain (mis. Gemini), buat file implementasi yang memenuhi interface `ai.Provider`, lalu daftarkan satu `case` baru di factory:

```go
// internal/integration/ai/factory.go
case "gemini":
    return NewGemini(GeminiConfig{APIKey: cfg.APIKey, BaseURL: cfg.BaseURL, DefaultModel: cfg.Model})
```

Selesai — `AI_PROVIDER=gemini` langsung bisa dipakai.

---

## Testing Integrasi

Layer integrasi diuji penuh tanpa memanggil API sungguhan, memakai `httptest.NewServer` sebagai mock:

| Test                              | Yang diverifikasi                                               |
| --------------------------------- | --------------------------------------------------------------- |
| `httpclient/client_test.go`       | header auth, body terkirim, decode response, error 4xx, timeout |
| `ai/openai_test.go`               | payload `/chat/completions`, Bearer token, parsing usage        |
| `ai/anthropic_test.go`            | pemisahan system prompt, header `x-api-key`, parsing `content`  |
| `ai/factory_test.go`              | pemetaan `AI_PROVIDER` ke implementasi yang benar               |
| `service/ai_service_test.go`      | business logic pakai `fakeProvider` (tanpa HTTP)                |
| `payment/payment_test.go`         | Bearer key, body charge, default currency, validasi input       |
| `internalapi/internalapi_test.go` | header `X-Api-Key`, parsing produk, 404 → `(nil, nil)`          |

Jalankan:

```powershell
go test ./internal/integration/... ./internal/service/... -v
```

Pola kunci: untuk menguji **service**, buat `fakeProvider` yang memenuhi interface `ai.Provider`. Untuk menguji **provider**, arahkan `BaseURL` ke mock server `httptest`.
