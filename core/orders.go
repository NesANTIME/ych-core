package core

import (
	"context"
	"ych-core/config/model"
	"ych-core/function"

	"github.com/google/uuid"
)

func laboratoryStart(
	ctxG context.Context, interfaces *function.IfTap, order *model.LangHear) *model.VirtualMachine {

	virtualmachine := model.VirtualMachine{
		Ctx:       ctxG,
		Uuid:      uuid.New(),
		Name:      order.Name,
		Interface: interfaces.GetName(),
	}

	if err := interfaces.Create(); err != nil {
		return nil
	}

	if err := interfaces.Up(); err != nil {
		return nil
	}

	return &virtualmachine
}

func laboratoryStop() {

}
