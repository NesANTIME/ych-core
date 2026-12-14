package logger

import (
	"embed"
	_ "embed"
	"ych-core/config/structure"
)

//go:embed language/*.json
var lib embed.FS

var Language *structure.Language = &structure.Language{
	Use: "us", Lib: &lib,
}

func Warn(code string) string {
	return Language.Structure.Warn[code]
}

func Info(code string) string {
	return Language.Structure.Info[code]
}

func Err(code string) string {
	return Language.Structure.Errors[code]
}
