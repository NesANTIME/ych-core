package language

import (
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed *.json
var LibraryLogger embed.FS

type ContentLang struct {
	Use     string
	Library *embed.FS
	Content Structures
}

type Structures struct {
	Errors map[string]string `json:"errors"`
	Info   map[string]string `json:"info"`
	Warn   map[string]string `json:"warn"`
}

func (c *ContentLang) Set(use string) {
	switch use {
	case "es":
		c.Use = use
	default:
		c.Use = "us"
	}
}

func (c *ContentLang) Load() error {
	data, err := c.Library.ReadFile(fmt.Sprintf("%s.json", c.Use))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, &c.Content); err != nil {
		return err
	}
	return nil
}
