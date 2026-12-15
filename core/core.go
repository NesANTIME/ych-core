package core

import (
	"context"
	"ych-core/config/structure"
	"ych-core/function"
)

func inspector(ctx context.Context, cancel context.CancelFunc, chErr chan error) {
	defer cancel()

	for {
		select {
		case <-ctx.Done():
			return
		case err := <-chErr:
			if err != nil {
				return
			}
		}
	}
}

func Start(ctx context.Context, cancel context.CancelFunc, cfg *structure.Configure) {
	var (
		channelHear = make(chan structure.LangHear)
		channelErr  = make(chan error, 1)
	)

	go inspector(ctx, cancel, channelErr)

	// funcionalidades
	go function.RunHear(ctx, cfg, channelHear, channelErr)

}
