package util

import "context"

func WaitReady(ctx context.Context, readies ...<-chan struct{}) error {
	for _, ready := range readies {
		select {
		case <-ready:
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	return ctx.Err()
}
