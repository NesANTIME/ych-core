package function

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"time"
	"ych-core/config/content"
)

func HearRequest(ctx context.Context, cfg *content.Config, chHear chan<- content.LengHear, chErr chan<- error) {
	connTemp, err := net.DialTimeout("unix", cfg.Path.SocketRequest, 500*time.Millisecond)
	if err != nil {
		slog.Error("fallo al intentar usar el 'socketHear', ya se esta usando en otra instancia",
			slog.String("sock", cfg.Path.SocketRequest), slog.Any("error", err),
		)
		chErr <- err
		return
	}

	connTemp.Close()

	if err := os.Remove(cfg.Path.SocketRequest); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Error("fallo al intentar restaurar el 'socketHear'",
			slog.String("file", cfg.Path.SocketRequest), slog.Any("error", err),
		)
		chErr <- err
		return
	}

	listener, err := net.Listen("unix", cfg.Path.SocketRequest)
	if err != nil {
		slog.Error("fallo al intentar conectarse al canal de comunicacion",
			slog.String("file", cfg.DirPath.Runtime), slog.Any("error", err),
		)
		chErr <- err
		return
	}

	stop := context.AfterFunc(ctx, func() { listener.Close() })
	defer stop()
	defer os.Remove(cfg.Path.SocketRequest)

	if err := os.Chmod(cfg.Path.SocketRequest, 0600); err != nil {
		slog.Error("fallo al intentar cambiar privilegios de acceso al canal de comunicacion",
			slog.String("file", cfg.Path.SocketRequest), slog.Any("error", err),
		)
		chErr <- err
		return
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return
			}

			slog.Error("fallo al aceptar conexion", slog.Any("error", err))
			chErr <- err
			return
		}

		go func(conn net.Conn) {
			slog.Info("cliente conectado...")
			defer conn.Close()

			stop := context.AfterFunc(ctx, func() { conn.Close() })
			defer stop()

			decoder := json.NewDecoder(conn)
			for {
				var message content.LengHear

				if err := decoder.Decode(&message); err != nil {
					if err != io.EOF && ctx.Err() == nil {
						slog.Warn("fallo al leer mensaje", slog.Any("error", err))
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
