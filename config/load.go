package config

import (
	"log/slog"
	"os"
	"path/filepath"
	"ych-core/config/content"
)

func verifyDir(dir func() (string, error)) (string, error) {
	path, err := dir()
	if err != nil {
		slog.Error("fallo al obtener directorios del usuario",
			slog.String("directorio", path), slog.Any("error", err),
		)
		return "", err
	}

	path = filepath.Join(path, "youcanhack")
	os.MkdirAll(path, 0755)

	return path, nil
}

func Load() (*content.Config, error) {
	var (
		config content.Config
		err    error
	)

	// ---

	config.DirPath.Cache, err = verifyDir(os.UserCacheDir)
	if err != nil {
		return nil, err
	}

	config.DirPath.Config, err = verifyDir(os.UserConfigDir)
	if err != nil {
		return nil, err
	}

	config.DirPath.Share, err = verifyDir(func() (string, error) {
		path, err := os.UserHomeDir()
		if err != nil {
			return path, err
		}
		return filepath.Join(path, ".local", "share"), nil
	})

	config.DirPath.Runtime, err = verifyDir(func() (string, error) {
		dirRuntime := os.Getenv("XDG_RUNTIME_DIR")

		if dirRuntime == "" {
			slog.Error("fallo al intentar obtener la variable de entorno",
				slog.String("var", "XDG_RUNTIME_DIR"), slog.Any("error", err),
			)
			return dirRuntime, err
		}
		return dirRuntime, nil
	})

	// ---

	// socket de comunicacion
	config.Path.SocketRequest = filepath.Join(config.DirPath.Runtime, "hear.sock")

	return &config, nil
}
