package function

import (
	"errors"
	"fmt"
	"log/slog"
	"os/exec"
	"sync"
	"ych-core/config/model"

	"ych-core/logger"

	"github.com/google/uuid"
)

const (
	starting model.StatusMachine = "starting"
	up       model.StatusMachine = "up"
	down     model.StatusMachine = "down"
	stopping model.StatusMachine = "stopping"
	failed   model.StatusMachine = "failed"
)

type ManagerMachine struct {
	machines map[uuid.UUID]*model.VirtualMachine
	mutex    sync.RWMutex
}

func NewManagerMachine() *ManagerMachine {
	return &ManagerMachine{
		machines: make(map[uuid.UUID]*model.VirtualMachine),
	}
}

// ---

func (m *ManagerMachine) StartMachine(machine *model.VirtualMachine, cfg *model.Configuration) error {
	if machine == nil {
		err := logger.CodeError("0x24799M")
		slog.Error(err)

		machine.Status = failed
		return errors.New(err)
	}

	m.mutex.Lock()
	if _, exists := m.machines[machine.Uuid]; exists {
		m.mutex.Unlock()
		return fmt.Errorf("machine %s already exists", machine.Uuid)
	}
	m.mutex.Unlock()

	if machine.Interface == nil {
		err := logger.CodeError("0x24799M")
		slog.Error(err, slog.String("interface", machine.Interface.Stop()))

		machine.Status = failed
		return errors.New(err)
	}

	machine.Status = starting

	cmd := exec.CommandContext(
		machine.Ctx, "qemu-system-x86_64", "-enable-kvm",
		"-m", "1024", "-smp", "2",
		"-cdrom", cfg.PathFile.VirtualMachineIso,
		"-netdev", fmt.Sprintf("tap,id=net0,ifname=%s,script=no,downscript=no", machine.Interface),
		"-device", "virtio-net-pci,netdev=net0",
		"-display", "gtk",
	)

	cmd.Stdout = nil
	cmd.Stderr = nil

	if err := cmd.Start(); err != nil {
		slog.Error(logger.CodeError("0x84713M"), slog.Any("error", err))
		machine.Status = failed
		return err
	}

	machine.Cmd = cmd
	machine.Pid = cmd.Process.Pid
	machine.Status = up

	m.mutex.Lock()
	m.machines[machine.Uuid] = machine
	m.mutex.Unlock()

	slog.Info(logger.CodeInfo("0x17408M"), slog.String("uuid-machine", string(machine.Uuid[:])))

	go func() {
		err := cmd.Wait()

		m.mutex.Lock()
		defer m.mutex.Unlock()

		machine.Cmd = nil
		machine.Pid = 0

		if err != nil {
			machine.Status = failed

			slog.Error(logger.CodeError("0x10874M"),
				slog.String("machine", machine.Name),
				slog.Any("error", err),
			)

		} else {
			machine.Status = down
		}
	}()

	return nil
}

func (m *ManagerMachine) StopMachine(id uuid.UUID) error {
	m.mutex.Lock()
	machine, exists := m.machines[id]

	if !exists {
		m.mutex.Unlock()

		slog.Error(
			logger.CodeError("0x18371M"),
			slog.String("machine", id.String()),
		)

		return fmt.Errorf("machine %s not found", id)
	}

	if machine.Cmd == nil || machine.Cmd.Process == nil {
		m.mutex.Unlock()
		return fmt.Errorf("machine %s is not running", id)
	}

	err := machine.Cmd.Process.Kill()
	m.mutex.Unlock()

	if err != nil {
		return fmt.Errorf("failed to stop machine %s: %w", id, err)
	}

	return nil
}
