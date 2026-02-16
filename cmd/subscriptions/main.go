package main

// @title Subscription Aggregator API
// @version 1.0
// @description API для управления подписками (CRUDL) и расчёта суммарной стоимости за период
// @host localhost:8080
// @BasePath /

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"subscription-aggregator-test/internal/config"
	repo "subscription-aggregator-test/internal/repository/postgres"
	httptransport "subscription-aggregator-test/internal/transport/http"
	"subscription-aggregator-test/internal/usecase"
	"subscription-aggregator-test/pkg/migrate"
	postgres_conn "subscription-aggregator-test/pkg/postgres"
)

func main() {
	log.SetFlags(0)
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})))

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}
	slog.Info("config loaded", "port", cfg.HTTPPort, "db", cfg.DatabaseCfg.DB)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := migrate.RunContext(ctx, cfg.DatabaseCfg, "migrations"); err != nil {
		slog.Warn("migrations failed or skipped", "err", err)
	}

	db, err := postgres_conn.New(cfg.DatabaseCfg)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()
	slog.Info("database connected")

	subscriptionRepo := repo.NewSubscriptionRepository(db)
	uc := usecase.NewSubscriptionUseCase(subscriptionRepo)
	handler := httptransport.NewHandler(uc)
	router := httptransport.NewRouter(handler)

	srv := &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		slog.Info("http server starting", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("http server error", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("shutting down server")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("server shutdown error", "err", err)
	}
	slog.Info("server stopped")
}