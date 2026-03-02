package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/open-governor/open-governor/internal/auth"
	"github.com/open-governor/open-governor/internal/config"
	"github.com/open-governor/open-governor/internal/db"
	"github.com/open-governor/open-governor/internal/logger"
	"github.com/open-governor/open-governor/internal/registry"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel)
	defer log.Sync()

	var svc *registry.Service

	ctx := context.Background()
	pool, err := db.NewPostgresPool(ctx, cfg.PostgresDSN, log)
	if err != nil {
		log.Warn("PostgreSQL not available, using in-memory store", zap.Error(err))
		svc = registry.NewService(log)
	} else {
		defer pool.Close()
		svc = registry.NewServiceWithStore(registry.NewPostgresStore(pool, log), log)
		log.Info("registry using PostgreSQL store")
	}
	svc.SetJWTSecret(cfg.JWTSecret)

	apiURL := fmt.Sprintf("http://localhost:%d", cfg.APIPort)
	if host := os.Getenv("API_HOST"); host != "" {
		apiURL = fmt.Sprintf("http://%s:%d", host, cfg.APIPort)
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://dashboard:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Governor-Passport"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	r.Route("/api/v1/registry", func(r chi.Router) {
		if cfg.Env == "production" || cfg.Env == "prod" {
			r.Use(auth.APIKeyMiddleware(apiURL))
		} else {
			r.Use(auth.OptionalAPIKeyMiddleware(apiURL))
		}
		r.Get("/agents", svc.ListAgents)
		r.Post("/agents", svc.CreateAgent)
		r.Get("/agents/{id}", svc.GetAgent)
		r.Put("/agents/{id}", svc.UpdateAgent)
		r.Delete("/agents/{id}", svc.DeleteAgent)
		r.Get("/agents/{id}/versions", svc.ListVersions)
		r.Post("/agents/{id}/rollback", svc.RollbackAgent)
	})

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.RegistryPort),
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	go func() {
		log.Info("registry server starting", zap.Int("port", cfg.RegistryPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("registry server failed", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down registry server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(shutdownCtx)
}
