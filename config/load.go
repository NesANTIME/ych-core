package config

import (
	"log/slog"
	"os"
	"path/filepath"
	"ych-core/config/structure"
)

func Load() (*structure.Configure, error) {
	var (
		cfg structure.Configure
		err error
	)

	// montaje de rutas de trabajo ---
	cfg.WorkDir.Runtime, err = verifyDir(func() (string, error) {
		diruntime := os.Getenv("XDG_RUNTIME_DIR")
		if diruntime == "" {
			slog.Error("Failed to get environment variable", slog.String("var", "XDG_RUNTIME_DIR"),
				slog.Any("error", err),
			)
			return diruntime, err
		}
		return diruntime, nil
	})

	cfg.WorkDir.Cache, err = verifyDir(os.UserCacheDir)
	if err != nil {
		return nil, err
	}

	cfg.WorkDir.Config, err = verifyDir(os.UserConfigDir)
	if err != nil {
		return nil, err
	}

	cfg.WorkDir.Share, err = verifyDir(func() (string, error) {
		path, err := os.UserHomeDir()
		if err != nil {
			return path, err
		}
		return filepath.Join(path, ".local", "share"), nil
	})

	// valores ---
	cfg.PathFile.Settings = filepath.Join(cfg.WorkDir.Config, "config.toml")
	cfg.PathFile.SocketHear = filepath.Join(cfg.WorkDir.Runtime, "hear.sock")

	// montaje de configuracion ---
	settings, err := readSettings(cfg.PathFile.Settings)
	if err != nil {
		return nil, err
	}

	cfg.Setting = *settings

	return &cfg, nil
}
