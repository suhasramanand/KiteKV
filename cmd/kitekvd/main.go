package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"kitek/internal/config"
	"kitek/internal/server"
)

func main() {
	configPath := flag.String("config", os.Getenv("KITEKV_CONFIG"), "path to JSON config file (optional; env still overrides)")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}

	var log *slog.Logger
	if cfg.LogJSON {
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	} else {
		log = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	slog.SetDefault(log)

	srv, err := server.New(cfg)
	if err != nil {
		log.Error("server init", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Info("kitekvd listening", "addr", srv.Addr().String())
	if err := srv.Run(ctx, log); err != nil {
		log.Error("run", "err", err)
		os.Exit(1)
	}
	log.Info("kitekvd stopped")
}
