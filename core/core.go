package core

import (
	"context"
	"time"
	"ych-core/config/content"
	"ych-core/core/function"
)

var (
	channelHear = make(chan content.LengHear)
	channelErr  = make(chan error, 1)
)

func Inspector(ctx context.Context, cancel context.CancelFunc) {
	for {
		select {
		case <-ctx.Done():
			return

		case err := <-channelErr:
			if err != nil {
				cancel()
			}
			time.Sleep(1 * time.Second)
		}
	}
}

func Start(ctx context.Context, configuration *content.Config) {
	go function.HearRequest(ctx, configuration, channelHear, channelErr)

	time.Sleep(100 * time.Second)
}
