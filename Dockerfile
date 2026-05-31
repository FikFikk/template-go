# syntax=docker/dockerfile:1

# --- Tahap build: kompilasi binary statis ---
FROM golang:1.25-alpine AS builder

# Argumen versi di-inject ke binary via ldflags.
ARG VERSION=dev
ARG COMMIT=none
ARG BUILD_TIME=unknown

WORKDIR /app

# Cache layer dependency: salin go.mod/go.sum dulu lalu download.
COPY go.mod go.sum ./
RUN go mod download

# Salin sisa source lalu build binary statis (CGO off agar portable).
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags "-s -w \
      -X template-go/internal/version.Version=${VERSION} \
      -X template-go/internal/version.Commit=${COMMIT} \
      -X template-go/internal/version.BuildTime=${BUILD_TIME}" \
    -o /app/bin/api ./cmd/api

# --- Tahap runtime: image minimal tanpa toolchain ---
FROM alpine:3.20

# Sertifikat root untuk panggilan HTTPS keluar (mis. ke API AI/payment).
RUN apk add --no-cache ca-certificates && \
    addgroup -S app && adduser -S app -G app

WORKDIR /app
COPY --from=builder /app/bin/api /app/api

# Jalankan sebagai non-root demi keamanan.
USER app

EXPOSE 8080
ENTRYPOINT ["/app/api"]
