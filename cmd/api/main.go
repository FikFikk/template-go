package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"template-go/internal/apikey"
	"template-go/internal/config"
	"template-go/internal/database"
	"template-go/internal/handler"
	"template-go/internal/integration/ai"
	"template-go/internal/integration/payment"
	"template-go/internal/mongodb"
	"template-go/internal/router"
	"template-go/internal/service"
)

func main() {
	// Inisialisasi logger terstruktur (JSON) bawaan stdlib
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	// Muat konfigurasi dari environment / file .env
	cfg, err := config.Load()
	if err != nil {
		logger.Error("gagal memuat konfigurasi", "error", err)
		os.Exit(1)
	}

	// Manager API key berbasis waktu (rotasi sesuai cfg.APIKeyRotation)
	keyManager := apikey.New(cfg.APIKeySecret, cfg.APIKeyRotation)

	// healthCheckers mengumpulkan datastore aktif untuk diperiksa di /health.
	healthCheckers := map[string]handler.DBHealthChecker{}

	// Database SQL bersifat opsional: aktif hanya bila DB_DRIVER & DB_DSN diisi.
	var db *database.DB
	if cfg.DBDriver != "" && cfg.DBDSN != "" {
		var err error
		db, err = database.New(context.Background(), database.Config{
			Driver: cfg.DBDriver,
			DSN:    cfg.DBDSN,
		})
		if err != nil {
			logger.Error("gagal koneksi database", "error", err)
			os.Exit(1)
		}
		// Pastikan koneksi ditutup saat aplikasi berhenti.
		defer func() { _ = db.Close() }()
		healthCheckers["database"] = db
		logger.Info("database terhubung", "driver", cfg.DBDriver)
	}

	// MongoDB bersifat opsional: aktif hanya bila MONGO_URI diisi.
	var mongoDB *mongodb.DB
	if cfg.MongoURI != "" {
		var err error
		mongoDB, err = mongodb.New(context.Background(), mongodb.Config{
			URI:      cfg.MongoURI,
			Database: cfg.MongoDatabase,
		})
		if err != nil {
			logger.Error("gagal koneksi mongodb", "error", err)
			os.Exit(1)
		}
		// Tutup koneksi Mongo saat aplikasi berhenti.
		defer func() { _ = mongoDB.Close(context.Background()) }()
		healthCheckers["mongodb"] = mongoDB
		logger.Info("mongodb terhubung", "database", cfg.MongoDatabase)
	}

	// Health handler ikut memeriksa seluruh datastore yang aktif.
	healthHandler := handler.NewHealthHandler(healthCheckers)

	// Integrasi AI bersifat opsional: aktif hanya bila AI_API_KEY diisi.
	var aiHandler *handler.AIHandler
	if cfg.AIAPIKey != "" {
		provider, err := ai.NewProvider(ai.FactoryConfig{
			Provider: cfg.AIProvider,
			APIKey:   cfg.AIAPIKey,
			BaseURL:  cfg.AIBaseURL,
			Model:    cfg.AIModel,
		})
		if err != nil {
			logger.Error("gagal inisialisasi AI provider", "error", err)
			os.Exit(1)
		}
		aiHandler = handler.NewAIHandler(service.NewAIService(provider))
		logger.Info("integrasi AI aktif", "provider", provider.Name())
	}

	// Integrasi payment bersifat opsional: aktif bila PAYMENT_API_KEY diisi.
	var paymentHandler *handler.PaymentHandler
	if cfg.PaymentAPIKey != "" {
		client, err := payment.New(payment.Config{
			APIKey:  cfg.PaymentAPIKey,
			BaseURL: cfg.PaymentBaseURL,
		})
		if err != nil {
			logger.Error("gagal inisialisasi payment client", "error", err)
			os.Exit(1)
		}
		paymentHandler = handler.NewPaymentHandler(client)
		logger.Info("integrasi payment aktif")
	}

	// Bangun HTTP handler/router lengkap dengan middleware
	httpHandler := router.New(router.Deps{
		Config:         cfg,
		KeyManager:     keyManager,
		Logger:         logger,
		HealthHandler:  healthHandler,
		AIHandler:      aiHandler,
		PaymentHandler: paymentHandler,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpHandler,
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Jalankan server di goroutine terpisah agar bisa menunggu sinyal shutdown
	go func() {
		logger.Info("server berjalan", "env", cfg.AppEnv, "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server gagal berjalan", "error", err)
			os.Exit(1)
		}
	}()

	// Tunggu sinyal interrupt/terminate untuk graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("sinyal shutdown diterima, menutup server...")

	// Beri waktu maksimal 15 detik untuk menyelesaikan request berjalan
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("shutdown paksa karena timeout", "error", err)
		os.Exit(1)
	}

	logger.Info("server berhasil ditutup dengan baik")
}
