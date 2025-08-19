package logger

import (
	"fmt"
	"log/slog"
	"os"
)

// Logger is a simple logger

var defaultLogger *slog.Logger

// level specifies the logging level. It can be one of the following:
// "debug", "info", "warn", "error", "fatal", or "panic".
func Init(level string, format string, output string) error {
	var slogLevel slog.Level
	switch level {
	case "debug":
		slogLevel = slog.LevelDebug
	case "info":
		slogLevel = slog.LevelInfo
	case "warn":
		slogLevel = slog.LevelWarn
	case "error":
		slogLevel = slog.LevelError

	default:
		return fmt.Errorf("уровень логирования не поддерживается: %s", level)
	}

	var handler slog.Handler

	// Определяем обработчик в зависимости от формата
	switch format {
	case "json":
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slogLevel})
	case "text":
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{AddSource: true, Level: slogLevel})
	default:
		return fmt.Errorf("формат лога не поддерживается: %s", format)
	}

	// Если нужен вывод в файл
	if output != "stdout" {
		file, err := os.OpenFile(output, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return fmt.Errorf("не удалось открыть файл для логирования: %s", err)
		}
		handler = slog.NewJSONHandler(file, &slog.HandlerOptions{AddSource: true, Level: slogLevel})
	}

	// Создаем общий логгер
	defaultLogger = slog.New(handler)

	return nil
}

func GetLogger() *slog.Logger {
	return defaultLogger
}

func MError(msg, errorText string) string {
	return fmt.Sprintf("%s: %s", msg, errorText)
}
