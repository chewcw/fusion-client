package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"fusion-client/internal/config"
	"fusion-client/internal/handlers"
	"fusion-client/internal/logger"
	"fusion-client/internal/processor"
	"fusion-client/internal/services"
)

func main() {
	cfg, err := config.Load("")
	if err != nil {
		println("Failed to load config:", err.Error())
		os.Exit(1)
	}

	log := logger.Init(cfg.Logging.Level, cfg.Logging.Format)

	log.Info().Str("base_url", cfg.Service.BaseURL).Msg("starting fusion-client")

	client := services.NewFusionServiceClient(cfg, log)
	defer client.Close()

	dbHandler := handlers.NewStubDataHandler()
	forwarder := handlers.NewStubForwarder()

	proc := processor.NewPollingProcessor(client, dbHandler, forwarder)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Info().Msg("shutdown signal received")
		cancel()
	}()

	log.Info().Msg("starting processor")
	if err := proc.Process(ctx); err != nil && err != context.Canceled {
		log.Error().Err(err).Msg("processor error")
		os.Exit(1)
	}

	log.Info().Msg("shutdown complete")
}
