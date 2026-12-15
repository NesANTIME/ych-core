package config

import (
	"log/slog"
	"os"
	"path/filepath"
	"ych-core/config/structure"

	"github.com/BurntSushi/toml"
)

func verifyDir(pathdir func() (string, error)) (string, error) {
	path, err := pathdir()
	if err != nil {
		slog.Error("failed to retrieve user directories", slog.String("directory", path),
			slog.Any("error", err),
		)
		return "", err
	}

	path = filepath.Join(path, "youcanhack")

	if err := os.MkdirAll(path, 0755); err != nil {
		slog.Error("failed to create directory", slog.String("directory", path),
			slog.Any("error", err),
		)
		return "", err
	}
	return path, nil
}

func readSettings(pathfile string) (*structure.Settings, error) {
	var settings structure.Settings

	if _, err := toml.DecodeFile(pathfile, &settings); err != nil {
		slog.Error("The attempt to decode the configuration file failed.",
			slog.String("path to the file", pathfile), slog.Any("error", err),
		)
		return nil, err
	}

	return &settings, nil
}
