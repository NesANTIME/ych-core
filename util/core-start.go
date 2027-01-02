package util

import (
	"context"
	"ych-core/config/model"
)

// core/core.go
func Monitor(controller *model.ContextProcess, chErr chan error) {
	defer func() {
		controller.StopContext()
		controller.WaitGroup.Done()
	}()

	for {
		select {
		case <-controller.Context.Done():
			return

		case err := <-chErr:
			if err != nil {
				return
			}
		}
	}
}

// core/core.go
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
