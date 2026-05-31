# Dokumentasi API

Panduan cara mengonsumsi API dari `template-go`. Berisi base URL, autentikasi, daftar endpoint, contoh request di beberapa bahasa, dan cara klien produksi menghitung rotating API key sendiri.

- [Base URL](#base-url)
- [Autentikasi](#autentikasi)
- [Format Response](#format-response)
- [Daftar Endpoint](#daftar-endpoint)
  - [GET /health](#get-health)
  - [GET /api/v1/ping](#get-apiv1ping)
  - [GET /dev/api-key](#get-devapi-key)
- [Menghitung Rotating API Key di Sisi Klien](#menghitung-rotating-api-key-di-sisi-klien)
- [Penanganan Error](#penanganan-error)

---

## Base URL

| Environment | Base URL                   |
| ----------- | -------------------------- |
| Local       | `http://localhost:8080`    |
| Production  | `https://api.domainmu.com` |

Semua contoh di bawah memakai base URL lokal.

---

## Autentikasi

Endpoint dibagi tiga kategori:

| Kategori    | Header yang dibutuhkan      | Keterangan                                      |
| ----------- | --------------------------- | ----------------------------------------------- |
| Publik      | _(tidak ada)_               | Bebas diakses, mis. `/health`                   |
| Terproteksi | `X-Api-Key: <key-berotasi>` | Wajib di semua endpoint `/api/v1/*`             |
| Dev         | `X-Api-Dev: ashari0716`     | Alternatif key statis, **hanya non-production** |

Aturan validasi:

- **`X-Api-Key`** → key yang berubah otomatis tiap 30 menit (lihat [cara menghitungnya](#menghitung-rotating-api-key-di-sisi-klien)). Key window sebelumnya masih diterima selama 1 window agar tidak gagal saat pergantian.
- **`X-Api-Dev`** → key statis `ashari0716` untuk mempermudah testing. Otomatis nonaktif bila `APP_ENV=production`.

> Cukup kirim **salah satu** header. Bila keduanya ada, `X-Api-Dev` dicek lebih dulu (di non-production).

---

## Format Response

Semua response memakai envelope JSON yang konsisten:

```json
{
  "success": true,
  "message": "pesan ringkas",
  "data": { "...": "..." },
  "error": "muncul hanya saat gagal"
}
```

| Field     | Tipe    | Kapan muncul              |
| --------- | ------- | ------------------------- |
| `success` | boolean | Selalu                    |
| `message` | string  | Opsional, saat ada pesan  |
| `data`    | object  | Saat sukses & ada payload |
| `error`   | string  | Saat gagal                |

---

## Daftar Endpoint

### GET /health

Health check publik. Tidak butuh autentikasi. Cocok untuk liveness/readiness probe (Docker, Kubernetes, load balancer).

**curl**

```bash
curl http://localhost:8080/health
```

**PowerShell**

```powershell
Invoke-WebRequest -Uri "http://localhost:8080/health" -UseBasicParsing | Select-Object -ExpandProperty Content
```

**JavaScript (fetch)**

```javascript
const res = await fetch("http://localhost:8080/health");
const body = await res.json();
console.log(body);
```

**Response 200**

```json
{
  "success": true,
  "message": "service sehat",
  "data": {
    "status": "ok",
    "uptime": "10.6s",
    "go_version": "go1.25.3",
    "time": "2026-05-31T07:28:41+07:00"
  }
}
```

---

### GET /api/v1/ping

Contoh endpoint terproteksi. Wajib menyertakan API key.

**curl — pakai dev key (development)**

```bash
curl http://localhost:8080/api/v1/ping \
  -H "X-Api-Dev: ashari0716"
```

**curl — pakai rotating key (production)**

```bash
curl http://localhost:8080/api/v1/ping \
  -H "X-Api-Key: e23e8d1b37a71c269b245cf72ecfc9858e3d0cbb36ba668987cef0ac295186c6"
```

**PowerShell**

```powershell
Invoke-WebRequest -Uri "http://localhost:8080/api/v1/ping" `
  -Headers @{ "X-Api-Dev" = "ashari0716" } -UseBasicParsing |
  Select-Object -ExpandProperty Content
```

**JavaScript (fetch)**

```javascript
const res = await fetch("http://localhost:8080/api/v1/ping", {
  headers: { "X-Api-Key": "<key-aktif>" },
});
const body = await res.json();
```

**Response 200**

```json
{
  "success": true,
  "message": "pong",
  "data": { "message": "request terautentikasi dengan benar" }
}
```

**Response 401 (tanpa/dengan key salah)**

```json
{ "success": false, "error": "header X-Api-Key wajib diisi" }
```

---

### GET /dev/api-key

Menampilkan rotating key yang valid saat ini beserta waktu kedaluwarsa. **Hanya aktif di non-production**. Berguna saat development agar tidak perlu menghitung HMAC manual.

```bash
curl http://localhost:8080/dev/api-key -H "X-Api-Dev: ashari0716"
```

**Response 200**

```json
{
  "success": true,
  "message": "API key window saat ini",
  "data": {
    "x_api_key": "e23e8d1b37a71c269b245cf72ecfc9858e3d0cbb36ba668987cef0ac295186c6",
    "expires_at": "2026-05-31T07:30:00+07:00"
  }
}
```

---

## Menghitung Rotating API Key di Sisi Klien

Di production endpoint `/dev/api-key` mati, jadi klien harus menghitung key sendiri. Algoritmanya stateless:

```
windowIndex = floor(unixSeconds / rotationSeconds)   // rotationSeconds = 30 * 60 = 1800
key         = hex( HMAC_SHA256(API_KEY_SECRET, string(windowIndex)) )
```

Klien dan server **harus memakai `API_KEY_SECRET` yang sama**. Berikut implementasinya:

**Node.js**

```javascript
const crypto = require("crypto");

// Hitung rotating API key untuk window saat ini
function generateApiKey(secret, rotationSeconds = 1800) {
  const windowIndex = Math.floor(Date.now() / 1000 / rotationSeconds);
  return crypto
    .createHmac("sha256", secret)
    .update(String(windowIndex))
    .digest("hex");
}

const key = generateApiKey(process.env.API_KEY_SECRET);
// kirim sebagai header: { "X-Api-Key": key }
```

**Python**

```python
import hmac, hashlib, time

# Hitung rotating API key untuk window saat ini
def generate_api_key(secret: str, rotation_seconds: int = 1800) -> str:
    window_index = int(time.time() // rotation_seconds)
    return hmac.new(
        secret.encode(),
        str(window_index).encode(),
        hashlib.sha256,
    ).hexdigest()

key = generate_api_key("ganti-dengan-secret")
# header: {"X-Api-Key": key}
```

**Go**

```go
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"
)

// generateAPIKey menghitung rotating key untuk window saat ini
func generateAPIKey(secret string, rotation time.Duration) string {
	window := time.Now().Unix() / int64(rotation.Seconds())
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(window, 10)))
	return hex.EncodeToString(mac.Sum(nil))
}
```

> **Pitfall:** pastikan jam klien & server tidak meleset jauh (>30 menit). Server memberi toleransi 1 window mundur, tapi clock skew besar tetap menyebabkan 401. Sinkronkan via NTP.

---

## Penanganan Error

| Status | Arti                                    | Contoh `error`                               |
| ------ | --------------------------------------- | -------------------------------------------- |
| 401    | API key tidak ada / salah / kedaluwarsa | `API key tidak valid atau sudah kedaluwarsa` |
| 404    | Endpoint tidak ditemukan                | _(default ServeMux)_                         |
| 500    | Error internal (panic ter-recover)      | `terjadi kesalahan internal`                 |

Selalu cek field `success` sebelum memproses `data`. Contoh pola aman di JavaScript:

```javascript
const res = await fetch(url, { headers });
const body = await res.json();
if (!body.success) {
  throw new Error(body.error ?? "request gagal");
}
return body.data;
```
