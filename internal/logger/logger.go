// Package logger provides structured logging configuration and setup
package logger

import (
	"fmt"
	"log/slog"
	"os"
)

// New configures a structured logger with the specified level and sets it as the default.
// This centralizes logger configuration to ensure consistent behavior across the application.
func New(level string) (*slog.Logger, error) {
	logLevel, err := parseLogLevel(level)
	if err != nil {
		return nil, err
	}

	opts := &slog.HandlerOptions{
		Level: logLevel,
	}

	handler := slog.NewTextHandler(os.Stdout, opts)
	logger := slog.New(handler)

	// Make this the default logger to capture logs from dependencies
	slog.SetDefault(logger)

	return logger, nil
}

func parseLogLevel(level string) (slog.Level, error) {
	switch level {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("invalid log level: %s (expected: debug, info, warn, error)", level)
	}
}

// SetLevel creates a new logger with the specified level and updates the default.
// This supports runtime log level changes without requiring application restart.
func SetLevel(logger *slog.Logger, level string) (*slog.Logger, error) {
	logLevel, err := parseLogLevel(level)
	if err != nil {
		return nil, err
	}

	opts := &slog.HandlerOptions{
		Level: logLevel,
	}

	handler := slog.NewTextHandler(os.Stdout, opts)
	newLogger := slog.New(handler)

	slog.SetDefault(newLogger)

	return newLogger, nil
}
