package util

import (
	"log/slog"
	"os"
	"ych-core/logger"

	"golang.org/x/sys/unix"
)

// function/ipc.go
func AcquireLock(pathfile string) (*os.File, error) {
	file, err := os.OpenFile(pathfile, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		slog.Error(logger.CodeError("0x00010U"),
			slog.String("filepath", pathfile),
			slog.Any("error", err),
		)

		return nil, err
	}

	if err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		slog.Error(logger.CodeError("0x00086U"),
			slog.String("filepath", pathfile),
			slog.Any("error", err),
		)

		file.Close()
		return nil, err
	}

	return file, nil
}
