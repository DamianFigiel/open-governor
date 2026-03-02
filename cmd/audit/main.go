package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/open-governor/open-governor/internal/audit"
	"github.com/open-governor/open-governor/internal/config"
	"github.com/open-governor/open-governor/internal/db"
	"github.com/open-governor/open-governor/internal/logger"
	governornats "github.com/open-governor/open-governor/internal/nats"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel)
	defer log.Sync()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	nc, err := governornats.NewClient(cfg.NatsURL, log)
	if err != nil {
		log.Warn("NATS not available, audit consumer disabled", zap.Error(err))
	} else {
		defer nc.Close()
		streamCtx, streamCancel := context.WithTimeout(ctx, 10*time.Second)
		defer streamCancel()
		nc.EnsureStream(streamCtx)
	}

	chClient := db.NewClickHouseClient(cfg.ClickHouseURL, "open_governor", log)
	if err := chClient.Ping(ctx); err != nil {
		log.Warn("ClickHouse not available, using in-memory store", zap.Error(err))
		chClient = nil
	} else {
		log.Info("connected to ClickHouse")
	}

	var recorder *audit.Recorder
	if nc != nil && chClient != nil {
		recorder = audit.NewRecorderWithClickHouse(nc, chClient, log)
	} else if nc != nil {
		recorder = audit.NewRecorder(nc, log)
	}

	if recorder != nil && nc != nil {
		go func() {
			if err := recorder.StartConsumer(ctx); err != nil {
				log.Error("failed to start audit consumer", zap.Error(err))
			}
		}()
		go func() {
			if err := recorder.StartRequestConsumer(ctx); err != nil {
				log.Error("failed to start request consumer", zap.Error(err))
			}
		}()
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://dashboard:3000"},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	r.Route("/api/v1/audit", func(r chi.Router) {
		r.Get("/events", makeListEventsHandler(recorder, chClient))
		r.Get("/requests", makeListRequestsHandler(chClient))
		r.Get("/costs", makeCostSummaryHandler(chClient))
		r.Get("/trace/{correlationId}", getTraceHandler)
		r.Get("/compliance/flags", listComplianceFlagsHandler)
	})

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.AuditPort),
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	go func() {
		log.Info("audit server starting", zap.Int("port", cfg.AuditPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("audit server failed", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down audit server")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	srv.Shutdown(shutdownCtx)
}

func makeListEventsHandler(recorder *audit.Recorder, ch *db.ClickHouseClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if ch != nil {
			rows, err := ch.QueryJSON(r.Context(),
				`SELECT
					e.*,
					r.prompt_text,
					r.response_text
				FROM audit_events e
				LEFT JOIN agent_requests r ON e.event_id = r.request_id
				ORDER BY e.timestamp DESC
				LIMIT 100`)
			if err == nil && len(rows) > 0 {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]interface{}{
					"events": rows,
					"total":  len(rows),
				})
				return
			}
		}

		if recorder != nil {
			events := recorder.GetEvents("", 100)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"events": events,
				"total":  len(events),
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"events":[],"total":0}`))
	}
}

func makeListRequestsHandler(ch *db.ClickHouseClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if ch != nil {
			rows, err := ch.QueryJSON(r.Context(),
				`SELECT * FROM agent_requests ORDER BY timestamp DESC LIMIT 100`)
			if err == nil {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]interface{}{
					"requests": rows,
					"total":    len(rows),
				})
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"requests":[],"total":0}`))
	}
}

func makeCostSummaryHandler(ch *db.ClickHouseClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		result := map[string]interface{}{
			"total_cost":    0.0,
			"total_tokens":  0,
			"request_count": 0,
			"by_agent":      []interface{}{},
		}

		if ch != nil {
			rows, err := ch.QueryJSON(r.Context(),
				`SELECT sum(cost_usd) as total_cost, sum(total_tokens) as total_tokens, count() as request_count FROM agent_requests`)
			if err == nil && len(rows) > 0 {
				result["total_cost"] = rows[0]["total_cost"]
				result["total_tokens"] = rows[0]["total_tokens"]
				result["request_count"] = rows[0]["request_count"]
			}

			byAgent, err := ch.QueryJSON(r.Context(),
				`SELECT agent_id, provider, model, sum(cost_usd) as total_cost, sum(total_tokens) as total_tokens, count() as request_count FROM agent_requests GROUP BY agent_id, provider, model ORDER BY total_cost DESC`)
			if err == nil {
				result["by_agent"] = byAgent
			}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}

func getTraceHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"nodes":[]}`))
}

func listComplianceFlagsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"flags":[],"total":0}`))
}
