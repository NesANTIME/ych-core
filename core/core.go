package core

import (
	"log/slog"
	"ych-core/config/model"
	"ych-core/function"
	"ych-core/logger"
	"ych-core/util"

	"github.com/google/uuid"
)

func Start(controller *model.ContextProcess, cfg *model.Configuration) {
	var (
		ManagerMachines function.ManagerMachine = *function.NewManagerMachine()

		channelHear = make(chan model.LangHear)
		channelErr  = make(chan error, 1)
	)

	defer controller.WaitGroup.Wait()

	controller.WaitGroup.Add(1)
	go util.Monitor(controller, channelErr)

	// ready

	readyHear := make(chan struct{})

	// ---
	// funciones
	controller.WaitGroup.Add(1)

	go function.RunHear(controller, cfg, channelHear, channelErr, readyHear)

	// ---

	if err := util.WaitReady(controller.Context, readyHear); err != nil {
		slog.Error(logger.CodeError("0x31480I"),
			slog.Any("error", err),
		)
		return
	}

loop:
	for {
		select {
		case <-controller.Context.Done():
			slog.Info(logger.CodeInfo("Ix2948"))
			break loop

		case order, ok := <-channelHear:
			if !ok {
				slog.Error(logger.CodeError("0x83171I"),
					slog.String("channel", "channelHear"),
				)

				break loop
			}

			switch order.Type {
			case "start-lab":
				ManagerMachines.StartMachine(
					laboratoryStart(
						controller.Context,
						function.NewIfTap(order.Name, cfg),
						&order,
					), cfg,
				)

			case "stop-lab":
				id, err := uuid.Parse(order.Uuid)
				if err != nil {
					slog.Warn(logger.CodeWarn("Wx37196W"), slog.Any("error", err))
					continue
				}

				ManagerMachines.StopMachine(id)
			}
		}
	}
}
