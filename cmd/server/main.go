package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/example/ai-gateway/internal/api"
	"github.com/example/ai-gateway/internal/auth"
	"github.com/example/ai-gateway/internal/config"
	"github.com/example/ai-gateway/internal/database"
	"github.com/example/ai-gateway/internal/keys"
	"github.com/example/ai-gateway/internal/providers"
	"github.com/example/ai-gateway/internal/user"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	if cfg.Environment == "DEVELOPMENT" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	db, err := database.NewConnection(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	if cfg.Environment == "DEVELOPMENT" {
		if err := database.RunMigrations(cfg.DatabaseURL); err != nil {
			log.Fatalf("failed to run migrations: %v", err)
		}
	}

	userRepo := user.NewRepository(db.DB)
	authService := auth.NewService(userRepo, cfg.JWT.Secret, cfg.JWT.Expiry)
	authHandler := api.NewAuthHandler(authService)
	keyStore := keys.NewUserKeyStore(db.DB)
	keyHandler := api.NewKeyHandler(keyStore)

	resolver := providers.NewPostgresResolver(db.DB)
	providerFactory := providers.NewProviderFactory()

	router := api.NewRouter(api.RouterDeps{
		Resolver:        resolver,
		KeyStore:        *keyStore,
		ProviderFactory: providerFactory,
		AuthHandler:     authHandler,
		KeyHandler:      keyHandler,
		JWTSecret:       cfg.JWT.Secret,
	})

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		log.Printf("starting server on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}

	log.Println("server exited gracefully")
}
