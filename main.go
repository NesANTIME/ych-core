package main

import (
	"context"
	"log/slog"
	"os"
	"ych-core/config"
	"ych-core/core"
	"ych-core/logger"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	logs := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logs)

	cfg, err := config.Load()
	if err != nil {
		return
	}

	logger.Language.SetUse("us")
	logger.Language.LoadLanguage()

	core.Start(ctx, cancel, cfg)
}
