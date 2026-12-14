package main

import (
	"context"
	"log/slog"
	"os"
	"ych-core/config"
	"ych-core/core"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	configuration, err := config.Load()
	if err != nil {
		os.Exit(1)
	}

	go core.Inspector(ctx, cancel)
	core.Start(ctx, configuration)
}
