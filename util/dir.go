package util

import (
	"log/slog"
	"os"
	"path/filepath"
)

func DirExists(dirpath func() (string, error), code os.FileMode) (string, error) {
	pathdir, err := dirpath()
	if err != nil {
		slog.Error("failed to retrieve user directories",
			slog.String("directory", pathdir),
			slog.Any("error", err),
		)
		return "", err
	}

	pathdir = filepath.Join(pathdir, "youcanhack")

	if err := os.MkdirAll(pathdir, code); err != nil {
		slog.Error("failed to create directory",
			slog.String("directory", pathdir),
			slog.Any("error", err),
		)
		return "", err
	}

	return pathdir, nil
}
