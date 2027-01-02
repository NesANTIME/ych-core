package config

import (
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"ych-core/config/model"
	"ych-core/util"
)

func Load() (*model.Configuration, error) {
	var (
		cfg model.Configuration
		err error
	)

	// valores por defecto

	cfg.User.IPC.MaxMsgBytes = 64 * 1024
	cfg.User.IPC.MaxLimiteConn = 2

	cfg.Dev.ISO = "https://dl-cdn.alpinelinux.org/alpine/v3.25/releases/x86_64/alpine-virt-3.25.1-x86_64.iso"

	// ---
	// carga de directorios de trabajo

	cfg.WorkDir.Config, err = util.DirExists(os.UserConfigDir, 0755)
	if err != nil {
		slog.Error("Failed to get environment variable",
			slog.String("var", "UserConfigDir"))

		return nil, err
	}

	cfg.WorkDir.Cache, err = util.DirExists(os.UserCacheDir, 0755)
	if err != nil {
		slog.Error("Failed to get environment variable",
			slog.String("var", "UserCacheDir"))

		return nil, err
	}

	cfg.WorkDir.Runtime, err = util.DirExists(func() (string, error) {
		diRuntime := os.Getenv("XDG_RUNTIME_DIR")
		if diRuntime == "" {
			slog.Error("Failed to get environment variable",
				slog.String("var", "XDG_RUNTIME_DIR"))

			return diRuntime, errors.New("XDG_RUNTIME_DIR is not defined")
		}

		return diRuntime, nil
	}, 0700)
	if err != nil {
		return nil, err
	}

	cfg.WorkDir.Share, err = util.DirExists(func() (string, error) {
		dirHome, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(dirHome, ".local", "share"), nil
	}, 0755)
	if err != nil {
		slog.Error("Failed to get environment variable",
			slog.String("var", "UserRuntimeDir"))

		return nil, err
	}

	// ---
	// carga de rutas a archivos

	cfg.PathFile.Setting = filepath.Join(cfg.WorkDir.Config, "config.toml")
	cfg.PathFile.SocketHear = filepath.Join(cfg.WorkDir.Runtime, "hear.sock")
	cfg.PathFile.VirtualMachineIso = filepath.Join(cfg.WorkDir.Share, "alpine-linux-vych.iso")

	// ---
	// verificacion de archivos

	if err := util.FindOutISO(&cfg); err != nil {
		slog.Error("failed to prepare virtual machine ISO",
			slog.String("component", "iso-manager"),
			slog.Any("error", err),
		)

		return nil, err
	}

	// ---
	// carga de ajustes el usuario

	settings, err := util.ReadSettings(cfg.PathFile.Setting)
	if err != nil {
		slog.Error("The attempt to decode the configuration file failed.",
			slog.String("path to the file", cfg.PathFile.Setting),
			slog.Any("error", err),
		)

		return nil, err
	}

	cfg.User.Setting = *settings

	// ---

	return &cfg, nil
}
