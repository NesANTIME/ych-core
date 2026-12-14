package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"ych-core/config"
	"ych-core/core"
	"ych-core/logger"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logs := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logs)

	cfg, err := config.Load()
	if err != nil {
		return
	}

	logger.Language.Set(cfg.Setting.Application.Language)
	if err := logger.Language.Load(); err != nil {
		slog.Error("failed to load language", slog.Any("error", err))
		os.Exit(1)
	}

	core.Start(ctx, stop, cfg)
}
