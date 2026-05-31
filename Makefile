.PHONY: help run dev build test cover lint vet fmt tidy clean docker-build docker-up docker-down

# Variabel versi di-inject ke binary saat build.
VERSION   ?= dev
COMMIT    := $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
BUILD_TIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w \
	-X template-go/internal/version.Version=$(VERSION) \
	-X template-go/internal/version.Commit=$(COMMIT) \
	-X template-go/internal/version.BuildTime=$(BUILD_TIME)

# Tampilkan daftar perintah yang tersedia
help:
	@echo "Perintah tersedia:"
	@echo "  make run          - Jalankan server (development)"
	@echo "  make dev          - Jalankan dengan hot-reload (butuh air)"
	@echo "  make build        - Compile binary + info versi ke folder bin/"
	@echo "  make test         - Jalankan seluruh unit test"
	@echo "  make cover        - Test + laporan coverage"
	@echo "  make lint         - Jalankan golangci-lint"
	@echo "  make vet          - Analisis statis kode"
	@echo "  make fmt          - Format seluruh kode"
	@echo "  make tidy         - Rapikan dependency go.mod"
	@echo "  make clean        - Hapus artefak build"
	@echo "  make docker-build - Build image Docker"
	@echo "  make docker-up    - Jalankan stack docker-compose"
	@echo "  make docker-down  - Hentikan stack docker-compose"

# Jalankan server langsung dari source
run:
	go run ./cmd/api

# Jalankan dengan hot-reload (install: go install github.com/air-verse/air@latest)
dev:
	air

# Build binary produksi dengan info versi
build:
	go build -ldflags "$(LDFLAGS)" -o bin/api ./cmd/api

# Jalankan unit test seluruh package
test:
	go test ./... -count=1

# Test dengan laporan coverage
cover:
	go test ./... -count=1 -coverprofile=coverage.out
	go tool cover -func=coverage.out

# Lint (install: https://golangci-lint.run/usage/install/)
lint:
	golangci-lint run

# Analisis statis
vet:
	go vet ./...

# Format kode
fmt:
	go fmt ./...

# Rapikan modul
tidy:
	go mod tidy

# Bersihkan hasil build
clean:
	go clean
	rm -rf bin/ tmp/ coverage.out

# Build image Docker dengan info versi
docker-build:
	docker build \
		--build-arg VERSION=$(VERSION) \
		--build-arg COMMIT=$(COMMIT) \
		--build-arg BUILD_TIME=$(BUILD_TIME) \
		-t template-go:$(VERSION) .

# Jalankan / hentikan stack development
docker-up:
	docker compose up -d --build

docker-down:
	docker compose down
