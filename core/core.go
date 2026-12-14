package core

import (
	"context"
	"time"
	"ych-core/config/structure"
)

var (
	channelErr = make(chan error, 1)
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

	time.Sleep(100 * time.Second)
	// funcionalidades

}
