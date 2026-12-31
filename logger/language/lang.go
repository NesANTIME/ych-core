package language

import (
	"embed"
	"encoding/json"
	"fmt"
)

type TypeLanguage string

const (
	US TypeLanguage = "us"
	ES TypeLanguage = "es"
)

//go:embed *.json
var Library embed.FS

// --

type ContentLanguage struct {
	Info  map[string]string `json:"information"`
	Warn  map[string]string `json:"warning"`
	Error map[string]string `json:"errors"`
}

func (c *ContentLanguage) Load(use TypeLanguage) error {
	data, err := Library.ReadFile(fmt.Sprintf("%s.json", use))
	if err != nil {
		return err
	}

	var content ContentLanguage

	if err := json.Unmarshal(data, &content); err != nil {
		return err
	}

	*c = content
	return nil
}
