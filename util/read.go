package util

import (
	"os"
	"ych-core/config/model"

	"github.com/pelletier/go-toml/v2"
)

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
