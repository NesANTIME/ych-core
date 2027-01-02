package model

import (
	"context"
	"os/exec"

	"github.com/google/uuid"
)

type StatusMachine string

type VirtualMachine struct {
	Ctx context.Context

	Uuid uuid.UUID
	Name string

	Interface string

	Pid int
	Cmd *exec.Cmd

	Status StatusMachine
}
