package logger

import (
	_ "embed"
	"log/slog"
	"ych-core/logger/language"
)

var Language language.ContentLang = language.ContentLang{
	Library: &language.LibraryLogger,
}

func Info(code string) string {
	value, ok := Language.Content.Info[code]
	if !ok {
		slog.Error("missing language key", slog.String("key", code))
		return ""
	}
	return value

}

func Warn(code string) string {
	value, ok := Language.Content.Warn[code]
	if !ok {
		slog.Error("missing language key: %s", slog.String("key", code))
		return ""
	}
	return value
}

func Err(code string) string {
	value, ok := Language.Content.Errors[code]
	if !ok {
		slog.Error("missing language key: %s", slog.String("key", code))
		return ""
	}
	return value
}
