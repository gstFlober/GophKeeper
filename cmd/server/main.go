package main

import (
	"context"
	"database/sql"
	_ "github.com/lib/pq"
	"gophKeeper/internal/adaptor/auth"
	"gophKeeper/internal/adaptor/crypto"
	"gophKeeper/internal/adaptor/database/postgresql"
	httpAd "gophKeeper/internal/adaptor/http"
	"gophKeeper/internal/config"
	"gophKeeper/internal/useCases"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Config struct {
	ServerAddress string
	DatabaseURL   string
	JWTSecret     string
	JWTExpiration time.Duration
}

func main() {
	configPath := getEnv("CONFIG_PATH", "config.yaml")
	cfg, err := config.LoadConfigWithEnvFallback(configPath)
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	log.Printf("Starting server with config:")
	log.Printf("  Database URL: %s", cfg.Database.URL)
	log.Printf("  Server Address: %s", cfg.Server.Address)

	db, err := sql.Open("postgres", cfg.Database.URL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	db.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.Database.ConnMaxLifetime)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Fatal("Failed to ping database:", err)
	}
	log.Printf("Database connection established successfully")

	userRepo := postgresql.NewUserRepositoryImpl(db)
	secretRepo := postgresql.NewSecretRepositoryImpl(db)
	passwordHasher := crypto.NewBCryptHasher(10)
	dataEncryptor := crypto.NewAESEncryptor()
	tokenManager := auth.NewJWTManager(cfg.JWT.Secret, cfg.JWT.Expiration)

	authUseCase := useCases.NewAuthService(userRepo, passwordHasher, tokenManager)
	secretUseCase := useCases.NewSecretService(secretRepo, dataEncryptor)

	router := httpAd.NewRouter(authUseCase, secretUseCase)

	server := &http.Server{
		Addr:         cfg.Server.Address,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	go func() {
		log.Printf("Server starting on %s", cfg.Server.Address)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed:", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel = context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
