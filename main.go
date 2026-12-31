package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"ych-core/config"
	"ych-core/config/model"
	"ych-core/core"
	"ych-core/logger"
)

func main() {
	ctxG, stopG := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopG()

	// logs
	logs := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logs)

	// configuracion
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", slog.Any("error", err))
		os.Exit(1)
	}

	// lenguage del logger
	if err := logger.Ychlog.SetLanguage(cfg.User.Setting.Application.Language); err != nil {
		slog.Error("failed to load language", slog.Any("error", err))
		os.Exit(1)
	}

	var (
		wg sync.WaitGroup

		controller model.ContextProcess = model.ContextProcess{
			Context:     ctxG,
			StopContext: stopG,
			WaitGroup:   &wg,
		}
	)

	// Iniciar daemon
	core.Start(&controller, cfg)
}
