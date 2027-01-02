package util

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
	"ych-core/config/model"

	"github.com/pelletier/go-toml/v2"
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

func ReadSettings(pathfile string) (*model.Settings, error) {
	data, err := os.ReadFile(pathfile)
	if err != nil {
		return nil, err
	}

	var settings model.Settings

	if err := toml.Unmarshal(data, &settings); err != nil {
		return nil, err
	}

	return &settings, nil
}

func FindOutISO(cfg *model.Configuration) error {
	downloadTimeout := 10 * time.Minute
	info, err := os.Stat(cfg.PathFile.VirtualMachineIso)

	switch {
	case err == nil:
		if !info.Mode().IsRegular() {
			return fmt.Errorf("ISO path is not a regular file: %s", cfg.PathFile.VirtualMachineIso)
		}

		if info.Size() == 0 {
			return fmt.Errorf("ISO file is empty: %s", cfg.PathFile.VirtualMachineIso)
		}

		slog.Info("ISO already exists",
			slog.String("path", cfg.PathFile.VirtualMachineIso),
			slog.Int64("size", info.Size()),
		)

		return nil

	case !errors.Is(err, os.ErrNotExist):
		return fmt.Errorf("failed to inspect ISO file: %w", err)
	}

	parsedURL, err := url.ParseRequestURI(cfg.Dev.ISO)
	if err != nil {
		return fmt.Errorf("invalid ISO URL: %w", err)
	}

	if parsedURL.Scheme != "https" && parsedURL.Scheme != "http" {
		return fmt.Errorf("unsupported ISO URL scheme: %s", parsedURL.Scheme)
	}

	if err := os.MkdirAll(filepath.Dir(cfg.PathFile.VirtualMachineIso), 0755); err != nil {
		return fmt.Errorf("failed to create ISO directory: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), downloadTimeout)
	defer cancel()

	client := &http.Client{Timeout: downloadTimeout}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cfg.Dev.ISO, nil)
	if err != nil {
		return fmt.Errorf("failed to create ISO request: %w", err)
	}

	slog.Info("starting Alpine ISO download",
		slog.String("url", cfg.Dev.ISO),
		slog.String("destination", cfg.PathFile.VirtualMachineIso),
	)

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to download ISO: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf(
			"unexpected HTTP status while downloading ISO: %s",
			resp.Status,
		)
	}

	tmp, err := os.CreateTemp(filepath.Dir(cfg.PathFile.VirtualMachineIso), ".ych-iso-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temporary ISO file: %w", err)
	}

	tmpName := tmp.Name()

	defer func() {
		tmp.Close()
		os.Remove(tmpName)
	}()

	written, err := io.Copy(tmp, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to write ISO: %w", err)
	}

	if written == 0 {
		return errors.New("downloaded ISO is empty")
	}

	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("failed to sync ISO file: %w", err)
	}

	if err := tmp.Close(); err != nil {
		return fmt.Errorf("failed to close temporary ISO: %w", err)
	}

	if err := os.Rename(tmpName, cfg.PathFile.VirtualMachineIso); err != nil {
		return fmt.Errorf("failed to move ISO to destination: %w", err)
	}

	slog.Info("Alpine ISO downloaded successfully",
		slog.String("path", cfg.PathFile.VirtualMachineIso),
		slog.Int64("size", written),
	)

	return nil
}
