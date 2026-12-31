package util

import (
	"ych-core/config/model"
)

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
