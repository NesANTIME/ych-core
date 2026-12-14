package structure

import (
	"embed"
	"encoding/json"
	"fmt"
)

type Language struct {
	Use       string
	Lib       *embed.FS
	Structure Structures
}

type Structures struct {
	Errors map[string]string `json:"errors"`
	Info   map[string]string `json:"info"`
	Warn   map[string]string `json:"warn"`
}

func (l Language) SetUse(lang string) {
	switch lang {
	case "es":
		l.Use = "es"
	default:
		l.Use = "us"
	}
}

func (l Language) LoadLanguage() error {
	data, err := l.Lib.ReadFile(fmt.Sprintf("language/%s.json", l.Use))
	if err != nil {
		return err
	}

	if err := json.Unmarshal(data, &l.Structure); err != nil {
		return err
	}

	return nil
}
