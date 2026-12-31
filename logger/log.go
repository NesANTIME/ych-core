package logger

import (
	"log/slog"
	"strings"
	"ych-core/logger/language"
)

var Ychlog Logger

type Logger struct {
	UseLang language.TypeLanguage
	Content language.ContentLanguage
}

func (l *Logger) SetLanguage(input string) error {
	lang := strings.ToLower(strings.TrimSpace(input))

	switch language.TypeLanguage(lang) {
	case language.ES, language.US:
		l.UseLang = language.TypeLanguage(lang)
	default:
		slog.Warn("failed to load language, not exists!", slog.String("language", input))
		l.UseLang = language.US
	}

	if err := l.Content.Load(l.UseLang); err != nil {
		slog.Error("failed to load language", slog.Any("error", err))
		return err
	}

	slog.Info("language successfully established", slog.String("language", string(l.UseLang)))
	return nil
}

// ---

func CodeInfo(code string) string {
	message, ok := Ychlog.Content.Info[code]
	if !ok {
		slog.Error("missing language key", slog.String("key", code))
		return code
	}

	return message
}

func CodeWarn(code string) string {
	message, ok := Ychlog.Content.Warn[code]
	if !ok {
		slog.Error("missing language key", slog.String("key", code))
		return code
	}

	return message
}

func CodeError(code string) string {
	message, ok := Ychlog.Content.Error[code]
	if !ok {
		slog.Error("missing language key", slog.String("key", code))
		return code
	}

	return message
}
