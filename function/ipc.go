package function

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"ych-core/config/model"
	"ych-core/logger"
	"ych-core/util"

	"golang.org/x/sys/unix"
)

func RunHear(controller *model.ContextProcess, cfg *model.Configuration,
	chHear chan model.LangHear, chErr chan error, ready chan struct{}) {

	funcPanic := util.NewPanic(controller.Context, chErr)

	defer controller.WaitGroup.Done()

	lock, err := util.AcquireLock(fmt.Sprintf("%s.lock", cfg.PathFile.SocketHear))
	if err != nil {
		slog.Error(logger.CodeError("0x00736U"),
			slog.Any("error", err),
		)

		funcPanic.Return(err)
		return
	}

	defer func() {
		unix.Flock(int(lock.Fd()), unix.LOCK_UN)
		lock.Close()
	}()

	if err := os.Remove(cfg.PathFile.SocketHear); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Error(logger.CodeError("0x00054U"),
			slog.Any("error", err),
		)

		funcPanic.Return(err)
		return
	}

	listener, err := net.Listen("unix", cfg.PathFile.SocketHear)
	if err != nil {
		slog.Error(logger.CodeError("0x00099U"),
			slog.Any("error", err),
		)

		funcPanic.Return(err)
		return
	}

	defer listener.Close()

	stop := context.AfterFunc(controller.Context, func() { listener.Close() })
	defer stop()

	if err := os.Chmod(cfg.PathFile.SocketHear, 0600); err != nil {
		slog.Error(logger.CodeError("0x00983U"),
			slog.Any("error", err),
		)

		funcPanic.Return(err)
		return
	}

	sem := make(chan struct{}, cfg.User.IPC.MaxLimiteConn)
	close(ready)

	for {
		conn, err := listener.Accept()
		if err != nil {
			if controller.Context.Err() != nil {
				return
			}

			slog.Error(logger.CodeError("0x00023U"),
				slog.Any("error", err),
			)

			funcPanic.Return(err)
			return
		}

		select {
		case sem <- struct{}{}:
		default:
			slog.Warn(logger.CodeWarn("Wx23228W"),
				slog.Int("max", cfg.User.IPC.MaxLimiteConn),
			)

			conn.Close()
			continue
		}

		go func(conn net.Conn) {
			slog.Info(logger.CodeInfo("Ix8972"))
			defer slog.Info(logger.CodeInfo("Ix8973"))
			defer func() {
				<-sem
				conn.Close()
			}()

			stop := context.AfterFunc(controller.Context, func() { conn.Close() })
			defer stop()

			scanner := bufio.NewScanner(conn)
			scanner.Buffer(make([]byte, 4096), cfg.User.IPC.MaxMsgBytes)

			for scanner.Scan() {
				var message model.LangHear

				decoder := json.NewDecoder(bytes.NewReader(scanner.Bytes()))
				decoder.DisallowUnknownFields()

				if err := decoder.Decode(&message); err != nil {
					if err != io.EOF && controller.Context.Err() == nil {
						slog.Warn(logger.CodeWarn("Wx98294W"),
							slog.Any("error", err),
						)
					}

					return
				}

				if _, err := decoder.Token(); err != io.EOF {
					slog.Warn(logger.CodeWarn("Wx39480W"),
						slog.Any("error", err),
					)

					return
				}

				select {
				case chHear <- message:
				case <-controller.Context.Done():
					return
				}
			}

			if err := scanner.Err(); err != nil {
				slog.Error(logger.CodeError("0x23824I"), slog.Any("error", err))
				return
			}

		}(conn)
	}

}
