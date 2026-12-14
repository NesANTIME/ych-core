package core

import (
	"context"
	"time"
	"ych-core/config/structure"
	"ych-core/function"
)

var (
	channelHear = make(chan structure.LangHear)
	channelErr  = make(chan error, 1)
)

func inspector(ctx context.Context, cancel context.CancelFunc) {
	defer cancel()

	for {
		select {
		case <-ctx.Done():
			return
		case err := <-channelErr:
			if err != nil {
				return
			}
		}
	}
}

func Start(ctx context.Context, cancel context.CancelFunc, cfg *structure.Configure) {
	go inspector(ctx, cancel)

	// funcionalidades
	go function.NewHear(ctx, cfg, channelHear, channelErr)

	time.Sleep(100 * time.Second)
}
