package function

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"ych-core/config/structure"
	"ych-core/logger"

	"golang.org/x/sys/unix"
)

func acquireLock(pathfile string) (*os.File, error) {
	file, err := os.OpenFile(pathfile, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		slog.Error(logger.Err("0x00010U"), slog.String("filepath", pathfile),
			slog.Any("error", err),
		)
		return nil, err
	}

	if err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		slog.Error(logger.Err("0x00086U"), slog.String("filepath", pathfile),
			slog.Any("error", err),
		)
		file.Close()
		return nil, err
	}

	return file, nil
}

func RunHear(
	ctx context.Context, cfg *structure.Configure, chHear chan<- structure.LangHear,
	chErr chan<- error) {

	lock, err := acquireLock(cfg.PathFile.SocketHear + ".lock")
	if err != nil {
		slog.Error(logger.Err("0x00736U"), slog.Any("error", err))
		chErr <- err
		return
	}

	defer func() {
		unix.Flock(int(lock.Fd()), unix.LOCK_UN)
		lock.Close()
	}()

	if err := os.Remove(cfg.PathFile.SocketHear); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Error(logger.Err("0x00054U"), slog.Any("error", err))
		chErr <- err
		return
	}

	listener, err := net.Listen("unix", cfg.PathFile.SocketHear)
	if err != nil {
		slog.Error(logger.Err("0x00099U"), slog.Any("error", err))
		chErr <- err
		return
	}

	stop := context.AfterFunc(ctx, func() { listener.Close() })
	defer stop()
	defer os.Remove(cfg.PathFile.SocketHear)

	if err := os.Chmod(cfg.PathFile.SocketHear, 0600); err != nil {
		slog.Error(logger.Err("0x00983U"), slog.Any("error", err))
		chErr <- err
		return
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return
			}

			slog.Error(logger.Err("0x00023U"), slog.Any("error", err))
			chErr <- err
			return
		}

		go func(conn net.Conn) {
			slog.Info(logger.Info("Ix8972"))
			defer slog.Info(logger.Info("Ix8973"))
			defer conn.Close()

			stop := context.AfterFunc(ctx, func() { conn.Close() })
			defer stop()

			decoder := json.NewDecoder(conn)
			decoder.DisallowUnknownFields()

			for {
				var message structure.LangHear

				if err := decoder.Decode(&message); err != nil {
					if err != io.EOF && ctx.Err() == nil {
						slog.Warn(logger.Warn("Wx98294W"), slog.Any("error", err))
					}
					return
				}

				select {
				case chHear <- message:
				case <-ctx.Done():
					return
				}
			}
		}(conn)
	}
}
